package ssh

import (
	"context"
	"crypto/ed25519"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestConnectionDiagnostics(t *testing.T) {
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		want   DiagnosticStatus
		last   string
		logins int32
	}{
		{"success", TestPassed, "SSH login", 1},
		{"unknown", TestFailed, "Host key", 0},
		{"changed", TestFailed, "Host key", 0},
		{"revoked", TestFailed, "Host key", 0},
		{"denied", TestFailed, "SSH login", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SSH_AUTH_SOCK", "")
			l, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			addr := []string{l.Addr().String()}
			record := knownhosts.Line(addr, signer.PublicKey()) + "\n"
			switch tc.name {
			case "unknown":
				record = ""
			case "changed":
				record = knownhosts.Line(addr, testHostKey(t)) + "\n"
			case "revoked":
				record = "@revoked " + record
			}
			path := hostFile(t, record)
			var attempts atomic.Int32
			server := &ssh.ServerConfig{
				PasswordCallback: func(
					_ ssh.ConnMetadata, password []byte,
				) (*ssh.Permissions, error) {
					attempts.Add(1)
					if tc.name == "denied" || string(password) != "secret-password" {
						return nil, errors.New("secret-server-message")
					}
					return nil, nil
				},
			}
			server.AddHostKey(signer)
			closed := make(chan bool, 1)
			go func() {
				raw, err := l.Accept()
				if err != nil {
					return
				}
				defer raw.Close()
				raw.SetDeadline(time.Now().Add(4 * time.Second))
				conn, channels, reqs, err := ssh.NewServerConn(raw, server)
				if err != nil {
					closed <- true
					return
				}
				defer conn.Close()
				go ssh.DiscardRequests(reqs)
				_, open := <-channels
				closed <- !open
			}()
			c := config.SSHConnection{
				Name: "secret-label", Username: "secret-user", UsePassword: true,
				Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Password: "secret-password",
			}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			var test Diagnostic
			report := test.Run(ctx, c)
			if report.Status != tc.want || report.Steps[len(report.Steps)-1].Stage != tc.last {
				t.Fatal(report.String())
			}
			select {
			case clean := <-closed:
				if !clean {
					t.Fatal("diagnostic opened a channel")
				}
			case <-ctx.Done():
				t.Fatal("left SSH transport open")
			}
			if attempts.Load() != tc.logins {
				t.Fatal("wrong number of credential attempts")
			}
			if strings.Contains(report.String(), "secret") ||
				strings.Contains(report.String(), c.Host) {
				t.Fatal("private content in report")
			}
			if tc.want == TestFailed && report.Advice == "" {
				t.Fatal("no recovery advice")
			}
			var total time.Duration
			for i, s := range report.Steps {
				total += s.Elapsed
				if i < len(report.Steps)-1 && report.StepStatus(i) != TestPassed {
					t.Fatal("earlier stage incorrectly failed")
				}
			}
			if total != report.Elapsed || total <= 0 {
				t.Fatal("incorrect stage timings")
			}
			report.Steps[0].Stage = "modified"
			if test.Run(ctx, c).Steps[0].Stage != "Settings" {
				t.Fatal("mutable result or repeated dial")
			}
			assertFile(t, path, record)
		})
	}
}

func TestDiagnosticCancellation(t *testing.T) {
	hostFile(t, "")
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c := config.SSHConnection{Username: "tester", UsePassword: true,
		Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var d Diagnostic
	result := make(chan DiagnosticReport, 1)
	go func() { result <- d.Run(ctx, c) }()
	l.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second))
	raw, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.ReadFull(raw, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	r := d.Snapshot()
	if r.Status != TestRunning || r.Steps[len(r.Steps)-1].Stage != "SSH handshake" {
		t.Fatal("no live progress")
	}
	cancel()
	select {
	case r := <-result:
		if r.Status != TestCanceled {
			t.Fatal(r.String())
		}
	case <-time.After(time.Second):
		t.Fatal("cancel blocked")
	}
	if _, err := io.Copy(io.Discard, raw); err != nil {
		t.Fatal("socket still open", err)
	}
}

func TestDiagnosticBlockedRoute(t *testing.T) {
	c := config.SSHConnection{
		Options: &config.SSHOptions{Blocked: []string{"private-token"}},
	}
	var d Diagnostic
	r := d.Run(t.Context(), c)
	if r.Status != TestFailed || len(r.Steps) != 1 ||
		strings.Contains(r.String(), "private-token") {
		t.Fatal("unsafe or unexpected diagnostic")
	}
}

func TestDiagnosticProxyRefusal(t *testing.T) {
	hostFile(t, "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Proxy-Authenticate", "private challenge")
		http.Error(w, "untrusted response", http.StatusProxyAuthRequired)
	}))
	defer srv.Close()
	s, err := config.LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.SaveProfile(config.Upstream{
		Name: "private proxy", Kind: config.HTTPConnect, Host: "127.0.0.1",
		Port: srv.Listener.Addr().(*net.TCPAddr).Port,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	c := config.SSHConnection{
		ID: "test", Options: &config.SSHOptions{Jumps: []config.SSHConnection{{
			Host: "gateway.invalid", Port: 22, Username: "operator", UsePassword: true,
		}}},
	}
	if err := s.Assign(c, id); err != nil {
		t.Fatal(err)
	}
	var d Diagnostic
	r := d.Run(t.Context(), c)
	last := r.Steps[len(r.Steps)-1]
	if last.Stage != "HTTP CONNECT" || last.Endpoint != "Jump 1" || r.Status != TestFailed ||
		!strings.Contains(r.Advice, "Proxy login") {
		t.Fatal("failed to isolate proxy refusal", r.String())
	}
	forbidden := []string{
		"private", "gateway.invalid", "operator", "untrusted response", "Host key",
	}
	for _, s := range forbidden {
		if strings.Contains(r.String(), s) {
			t.Fatal("unexpected report content")
		}
	}
}
