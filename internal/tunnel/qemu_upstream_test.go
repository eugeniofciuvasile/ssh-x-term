//go:build sxtvm && linux

package tunnel

import (
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// This loopback fixture can only connect to the disposable guest's SSH port.
// It never dials an address supplied by the requester.
func guestCONNECT(t *testing.T, host config.SSHConnection) (int, *atomic.Int32) {
	t.Helper()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(host.Port))
	hits := new(atomic.Int32)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "Basic " + base64.StdEncoding.EncodeToString([]byte("vm-user:proxy-test"))
		if r.TLS == nil || r.Header.Get("Proxy-Authorization") != want {
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		if r.Method != "CONNECT" || r.Host != addr {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		guest, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer guest.Close()
		client, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer client.Close()
		until := time.Now().Add(20 * time.Second)
		client.SetDeadline(until)
		guest.SetDeadline(until)
		hits.Add(1)
		fmt.Fprint(client, "HTTP/1.1 200 Connection established\r\n\r\n")
		go func() { io.Copy(guest, rw.Reader); guest.Close() }()
		io.Copy(client, guest)
	}))
	t.Cleanup(server.Close)
	// Trust only the synthetic proxy certificate in this disposable test process.
	dir := t.TempDir()
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	path := filepath.Join(dir, "fixture.pem")
	if err := os.WriteFile(path, cert, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", path)
	t.Setenv("SSL_CERT_DIR", dir)
	return server.Listener.Addr().(*net.TCPAddr).Port, hits
}

func checkVMUpstream(
	t *testing.T, store *config.SSHConfigManager, host config.SSHConnection, kind string,
) {
	t.Helper()
	s, err := config.LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	nested, err := store.Resolve("nested", "")
	if err != nil || len(nested.Options.Jumps) != 1 {
		t.Fatal("missing jump", err)
	}
	p := config.Upstream{Name: "Fixture", Host: "127.0.0.1", Kind: kind}
	var hits *atomic.Int32
	password := ""
	if kind == config.SOCKS5 {
		_, _, addr := protectedListener(t, host, 8)
		_, port, err := net.SplitHostPort(addr)
		if err != nil {
			t.Fatal(err)
		}
		p.Port, _ = strconv.Atoi(port)
		p.User, password = "client", "fixture-secret"
		// Only the guest can resolve and reach this test address.
		nested.Options.Jumps[0].Host = "echo.vm.test"
		nested.Options.Jumps[0].Port = 22
	} else {
		keyring.MockInit()
		p.Port, hits = guestCONNECT(t, host)
		p.TLS, p.User, password = true, "vm-user", "proxy-test"
	}
	id, err := s.SaveProfile(p, password)
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(os.Getenv("SXT_TEST_VM"), "sxt")
	inspect := func() string {
		t.Helper()
		report, err := exec.CommandContext(t.Context(), binary, "-G", "nested").Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(report)
	}
	before := inspect()
	if err := s.Assign(nested, id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Assign(nested, ""); err != nil {
			t.Error(err)
		}
		if err := s.Remove(id); err != nil {
			t.Error(err)
		}
	})
	// The guest identity filename contains "client", also the proxy user.
	// Verify the entire report against its baseline plus the safe route line.
	want := "upstream " + p.Summary() + "\n" + before
	if got := inspect(); got != want || strings.Contains(got, password) {
		t.Fatal("proxy inspection changed unrelated fields or disclosed credentials")
	}
	var check transport.Diagnostic
	report := check.Run(t.Context(), nested)
	if report.Status != transport.TestPassed || !strings.Contains(report.String(), "Jump 1") ||
		!strings.Contains(report.String(), "SSH login") ||
		strings.Contains(report.String(), password) {
		t.Fatalf("diagnostic failed: %s", report.String())
	}
	if kind == config.HTTPConnect && (!strings.Contains(report.String(), "Proxy TLS") ||
		!strings.Contains(report.String(), "HTTP CONNECT")) {
		t.Fatal("missing TLS CONNECT stages")
	}
	if kind == config.SOCKS5 && (!strings.Contains(report.String(), "SOCKS5") ||
		!strings.Contains(report.String(), "Proxy DNS requested")) {
		t.Fatal("missing SOCKS5 stages")
	}
	client, err := transport.NewClientContext(t.Context(), nested)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	out, err := session.Output("/bin/cat guest-marker")
	if err != nil || string(out) != "qemu-ready\n" {
		t.Fatal("proxy shell", err)
	}
	files, err := transport.NewSFTPClientContext(t.Context(), nested)
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	if dir, err := files.GetWorkingDir(); err != nil || dir != "/home/sxt" {
		t.Fatal("proxy SFTP", dir, err)
	}
	checkVMForwards(t, nested, false)
	if hits != nil && hits.Load() != 5 {
		t.Fatalf("expected five first-hop connections, got %d", hits.Load())
	}
}
