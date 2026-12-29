package tunnel

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func loginFrame(user, pass string) []byte {
	frame := append([]byte{1, byte(len(user))}, []byte(user)...)
	frame = append(frame, byte(len(pass)))
	return append(frame, []byte(pass)...)
}

func TestSOCKS5PasswordNegotiation(t *testing.T) {
	auth := newProxyAuth("alice", "secret")
	for _, tc := range []struct {
		name  string
		frame []byte
	}{
		{"wrong user", loginFrame("bob", "secret")},
		{"wrong password", loginFrame("alice", "wrong")},
		{"empty user", loginFrame("", "secret")},
		{"empty password", loginFrame("alice", "")},
		{"bad version", []byte{2, 5}},
		{"short user", []byte{1, 3, 'a'}},
		{"short password", []byte{1, 1, 'a', 4, 's'}},
		{"ambiguous boundary", loginFrame("alices", "ecret")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newExchange(append([]byte{5, 2, 0, 2}, tc.frame...))
			target, err := negotiateSOCKS5(c, auth)
			if !errors.Is(err, errProxyLogin) || target != "" ||
				!bytes.Equal(c.reply.Bytes(), []byte{5, 2, 1, 1}) {
				t.Fatal("wrong refusal")
			}
		})
	}
	user, pass := strings.Repeat("a", 255), strings.Repeat("b", 255)
	packet := append([]byte{5, 2, 0, 2}, loginFrame(user, pass)...)
	c := newExchange(append(packet, 5, 1, 0, 1, 192, 0, 2, 1, 0, 80))
	target, err := negotiateSOCKS5(c, newProxyAuth(user, pass))
	if err != nil || target != "192.0.2.1:80" || !bytes.Equal(c.reply.Bytes(), []byte{5, 2, 1, 0}) {
		t.Fatal("maximum length credentials failed", err)
	}
}

func protectedListener(
	t *testing.T, host config.SSHConnection, limit int,
) (*Engine, string, string) {
	t.Helper()
	return startProtectedListener(t, host, limit, false)
}

func startProtectedListener(
	t *testing.T, host config.SSHConnection, limit int, reconnect bool,
) (*Engine, string, string) {
	t.Helper()
	keyring.MockInit()
	store, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Load(); err != nil {
		t.Fatal(err)
	}
	if !host.Imported {
		if err := store.AddConnection(host); err != nil {
			t.Fatal(err)
		}
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr()
	l.Close()
	rule := config.TunnelConfig{
		ID: "protected", Type: config.TunnelTypeDynamic, BindPort: addr.(*net.TCPAddr).Port,
		ProxyUser: "client", MaxClients: limit, Reconnect: reconnect,
	}
	saved, err := config.SaveTunnel(store, host, rule, "", "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	rule = saved.Tunnels[len(saved.Tunnels)-1]
	t.Cleanup(func() {
		_, err := config.SaveTunnel(store, saved, config.TunnelConfig{}, rule.ID, "")
		if err != nil {
			t.Error(err)
		}
	})
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	t.Cleanup(e.StopAll)
	options := StartOptions{Store: store}
	if err := e.StartTunnelWithOptions(t.Context(), host, rule, LoopbackOnly, options); err != nil {
		t.Fatal(err)
	}
	return e, host.TunnelKey(rule.ID), addr.String()
}

func proxySocket(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(3 * time.Second))
	return c
}

func proxyLogin(t *testing.T, c net.Conn, pass string, status byte) {
	t.Helper()
	if _, err := c.Write([]byte{5, 2, 0, 2}); err != nil {
		t.Fatal(err)
	}
	readReply(t, c, []byte{5, 2})
	if _, err := c.Write(loginFrame("client", pass)); err != nil {
		t.Fatal(err)
	}
	readReply(t, c, []byte{1, status})
}

func TestProtectedProxy(t *testing.T) {
	host, _, _ := dynamicGateway(t)
	e, key, addr := protectedListener(t, host, 1)
	e.SetInspection(key, true)
	p := e.Proxy(key)
	anonymous := proxySocket(t, addr)
	anonymous.Write([]byte{5, 1, 0})
	readReply(t, anonymous, []byte{5, 255})
	waitClients(t, p, 0)
	proxyLogin(t, proxySocket(t, addr), "wrong", 1)
	waitClients(t, p, 0)
	c := proxySocket(t, addr)
	proxyLogin(t, c, "fixture-secret", 0)
	if s, ok := p.Snapshot(false); !ok || !s.PasswordRequired || s.MaxClients != 1 {
		t.Fatal("missing proxy policy")
	}
	overflow := proxySocket(t, addr)
	overflow.Write([]byte{5, 1, 2})
	if n, err := overflow.Read(make([]byte, 2)); n != 0 || err == nil || timeoutError(err) {
		t.Fatal("excess client was admitted or left waiting")
	}
	frame := append([]byte{5, 1, 0, 3, 12}, []byte("echo.invalid")...)
	c.Write(append(frame, 0, 80, 'o', 'k'))
	readReply(t, c, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0, 'o', 'k'})
	if info := e.GetRuntimeInfo(key); info.BytesIn != 2 || info.BytesOut != 2 {
		t.Fatal("counted authentication frames")
	}
	for _, sample := range e.GetRecentPackets(key) {
		if !bytes.Equal(sample.Data, []byte("ok")) {
			t.Fatal("captured non-payload data")
		}
	}
	c.Close()
	waitClients(t, p, 0)
	proxyLogin(t, proxySocket(t, addr), "fixture-secret", 0)
}

func timeoutError(err error) bool {
	var e net.Error
	return errors.As(err, &e) && e.Timeout()
}

func TestMissingProxyCredentialFailsBeforeDial(t *testing.T) {
	keyring.MockInit()
	host := config.SSHConnection{ID: "host", Host: "gateway.invalid", Port: 22}
	rule := config.TunnelConfig{
		ID: "protected", Type: config.TunnelTypeDynamic,
		BindPort:  FindNextAvailablePort("127.0.0.1", 1080),
		ProxyUser: "client", ProxyRef: "missing",
	}
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	defer e.StopAll()
	err := e.StartTunnel(t.Context(), host, rule, LoopbackOnly)
	if !errors.Is(err, config.ErrProxyKeyring) {
		t.Fatal("missing credential did not fail closed", err)
	}
	if rt := e.GetRuntimeInfo(host.TunnelKey(rule.ID)); rt.Status != StatusError {
		t.Fatal("expected failed startup")
	}
}

func TestProxyAdmissionLimit(t *testing.T) {
	p := newProxy(t.Context(), "one", "127.0.0.1:1080")
	p.limit = 3
	var group sync.WaitGroup
	for range 50 {
		group.Go(func() { p.admit() })
	}
	group.Wait()
	s, ok := p.Snapshot(false)
	if !ok || len(s.Clients) != 3 {
		t.Fatalf("admitted %d clients", len(s.Clients))
	}
	p.mu.Lock()
	c := p.clients[s.Clients[0].ID]
	p.mu.Unlock()
	p.remove(c)
	if p.admit() == nil || p.admit() != nil {
		t.Fatal("incorrect capacity after close")
	}
}

func FuzzSOCKS5Password(f *testing.F) {
	auth := newProxyAuth("alice", "fixture")
	f.Add(loginFrame("alice", "fixture"))
	f.Add(loginFrame("alice", "wrong"))
	f.Add([]byte{1, 1, 'a', 255})
	f.Fuzz(func(t *testing.T, frame []byte) {
		client := newExchange(frame)
		err := auth.authenticate(client)
		allowed := bytes.HasPrefix(frame, loginFrame("alice", "fixture"))
		if (err == nil) != allowed || client.reply.Len() != 2 {
			t.Fatal("credentials and outcome disagree")
		}
	})
}
