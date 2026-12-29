package ssh

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestUpstreamRouting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SSH_AUTH_SOCK", "")
	keyring.MockInit()
	target, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	s, err := config.LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	c := config.SSHConnection{
		ID: "test", Host: "127.0.0.1", Port: target.Addr().(*net.TCPAddr).Port,
		Username: "tester", UsePassword: true}
	seen := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Method + " " + r.Host
		http.Error(w, "private error", http.StatusForbidden)
	}))
	defer server.Close()
	p := config.Upstream{Name: "Test", Kind: config.HTTPConnect, Host: "127.0.0.1",
		Port: server.Listener.Addr().(*net.TCPAddr).Port}
	id, err := s.SaveProfile(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Assign(c, id); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		jump bool
		want string
	}{{false, target.Addr().String()}, {true, "relay.invalid:2222"}} {
		if test.jump {
			c.Options = &config.SSHOptions{Jumps: []config.SSHConnection{{
				Host: "relay.invalid", HostPattern: "hop", Port: 2222,
				Username: "jump", UsePassword: true,
			}}}
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		_, err := NewClientContext(ctx, c)
		cancel()
		if err == nil || !strings.Contains(err.Error(), "403") ||
			strings.Contains(err.Error(), "private") {
			t.Fatalf("unexpected proxy error %v", err)
		}
		select {
		case got := <-seen:
			if got != "CONNECT "+test.want {
				t.Fatal(got)
			}
		default:
			t.Fatal("proxy not contacted")
		}
	}
	target.(*net.TCPListener).SetDeadline(time.Now().Add(100 * time.Millisecond))
	if conn, err := target.Accept(); err == nil {
		conn.Close()
		t.Fatal("direct fallback")
	}
}

func TestHTTPProxyBanner(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	client.SetDeadline(time.Now().Add(2 * time.Second))
	go func() {
		req, err := http.ReadRequest(bufio.NewReader(server))
		if err != nil || req.Host != "[::1]:22" ||
			req.Header.Get("Proxy-Authorization") != "Basic dTpw" {
			server.Close()
			return
		}
		io.WriteString(server, "HTTP/1.1 200 OK\r\n\r\nSSH-2.0-guest\r\n")
		io.WriteString(server, "extra")
	}()
	connected, err := connectHTTP(client, "::1", 22, "u", "p")
	if err != nil {
		t.Fatal(err)
	}
	want := "SSH-2.0-guest\r\nextra"
	got := make([]byte, len(want))
	if _, err := io.ReadFull(connected, got); err != nil || string(got) != want {
		t.Fatal("lost SSH bytes", err)
	}
}

func TestSOCKSProxyExchange(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	client.SetDeadline(time.Now().Add(2 * time.Second))
	go func() {
		defer server.Close()
		for _, step := range []struct{ want, reply []byte }{
			{[]byte{5, 1, 2}, []byte{5, 2}},
			{[]byte{1, 1, 'u', 1, 'p'}, []byte{1, 0}},
			{[]byte{5, 1, 0, 3, 3, 'a', 'p', 'p', 0, 22}, []byte{5, 0, 0, 3, 1, 'a', 0, 0}},
		} {
			got := make([]byte, len(step.want))
			if _, err := io.ReadFull(server, got); err != nil || !bytes.Equal(got, step.want) {
				return
			}
			server.Write(step.reply)
		}
		io.WriteString(server, "SSH")
	}()
	if err := connectSOCKS(client, "app", 22, "u", "p"); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 3)
	if _, err := io.ReadFull(client, buf); err != nil || string(buf) != "SSH" {
		t.Fatal(err)
	}
}

func TestUpstreamCancellation(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	p := config.Upstream{ID: "test", Name: "fixture", Kind: config.SOCKS5,
		Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := dialUpstream(ctx, p, &config.SSHOptions{Network: "tcp"}, "echo.invalid", 22)
		done <- err
	}()
	listener.(*net.TCPListener).SetDeadline(time.Now().Add(2 * time.Second))
	raw, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.ReadFull(raw, make([]byte, 3)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("proxy ignored cancellation")
	}
	if _, err := raw.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatal("socket not released", err)
	}
}

func TestUpstreamDNS(t *testing.T) {
	name, err := proxyTarget(t.Context(), "missing.invalid", "tcp", false)
	if err != nil || name != "missing.invalid" {
		t.Fatal("resolved remotely requested name locally")
	}
	if _, err := proxyTarget(t.Context(), "missing.invalid", "tcp6", false); err == nil {
		t.Fatal("ignored address family")
	}
	name, err = proxyTarget(t.Context(), "localhost", "tcp4", true)
	if err != nil || name != "127.0.0.1" {
		t.Fatal(name, err)
	}
}

func TestUpstreamMappedIPv4(t *testing.T) {
	const mapped = "::ffff:192.0.2.5"
	for _, network := range []string{"tcp", "tcp4"} {
		name, err := proxyTarget(t.Context(), mapped, network, false)
		if err != nil || name != "192.0.2.5" {
			t.Fatalf("%s target = %q, err = %v", network, name, err)
		}
	}
	if _, err := proxyTarget(t.Context(), mapped, "tcp6", true); err == nil {
		t.Fatal("IPv4-mapped target bypassed IPv6-only policy")
	}
	name, err := proxyTarget(t.Context(), "2001:db8::5", "tcp6", false)
	if err != nil || name != "2001:db8::5" {
		t.Fatal("native IPv6 target changed", name, err)
	}
}

func TestUpstreamTLSBeforeLogin(t *testing.T) {
	// No trusted root for this server. Certificate failure must precede even a
	// failed keyring lookup and must never send an HTTP request.
	keyring.MockInitWithError(errors.New("locked"))
	defer keyring.MockInit()
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("untrusted proxy received a request")
	}))
	defer server.Close()
	p := config.Upstream{ID: "test", Name: "fixture", Host: "127.0.0.1",
		Port: server.Listener.Addr().(*net.TCPAddr).Port, Kind: config.HTTPConnect,
		User: "operator", Reference: "missing", TLS: true}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	_, err := dialUpstream(ctx, p, &config.SSHOptions{Network: "tcp"}, "echo.invalid", 22)
	if err == nil || !strings.Contains(err.Error(), "TLS verification") {
		t.Fatal("TLS not enforced", err)
	}
}

func TestUpstreamMethodDowngrade(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	defer client.Close()
	client.SetDeadline(time.Now().Add(time.Second))
	go func() {
		io.ReadFull(server, make([]byte, 3))
		server.Write([]byte{5, 0})
	}()
	if err := connectSOCKS(client, "app", 22, "login", "password"); err == nil ||
		!strings.Contains(err.Error(), "method") {
		t.Fatal("anonymous method accepted", err)
	}
}

func TestUpstreamBoundedReplies(t *testing.T) {
	for _, reply := range []string{
		"HTTP/1.1 200 OK\r\nX: " + strings.Repeat("x", 40<<10) + "\r\n\r\n",
		"HTTP/1.1 407 private-reason\r\nProxy-Authenticate: private-value\r\n\r\n",
		"HTTP/1.1 302 Redirect\r\nLocation: https://private.invalid/\r\n\r\n",
	} {
		client, server := net.Pipe()
		client.SetDeadline(time.Now().Add(2 * time.Second))
		go func() {
			defer server.Close()
			http.ReadRequest(bufio.NewReader(server))
			io.WriteString(server, reply)
		}()
		_, err := connectHTTP(client, "host", 22, "", "")
		client.Close()
		if err == nil ||
			strings.Contains(err.Error(), "private") {
			t.Fatal("unsafe CONNECT response", err)
		}
	}
}
