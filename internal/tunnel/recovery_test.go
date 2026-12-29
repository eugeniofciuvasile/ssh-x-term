package tunnel

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func waitStatus(t *testing.T, e *Engine, key string, want Status) RuntimeInfo {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		rt := e.GetRuntimeInfo(key)
		if rt.Status == want {
			return rt
		}
		if time.Now().After(deadline) || rt.Status == StatusError {
			t.Fatalf("want %s, got %s (%s)", want, rt.Status, rt.LastError)
		}
		time.Sleep(time.Millisecond)
	}
}

func recoveryFixture(
	t *testing.T,
) (*Engine, config.SSHConnection, config.TunnelConfig, <-chan net.Conn) {
	t.Helper()
	host, accepted, _ := dynamicGateway(t)
	e, rule := startRecoverable(t, host)
	return e, host, rule, accepted
}

func startRecoverable(t *testing.T, host config.SSHConnection) (*Engine, config.TunnelConfig) {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	rule := config.TunnelConfig{
		ID: "one", Type: config.TunnelTypeDynamic, BindPort: l.Addr().(*net.TCPAddr).Port,
		Reconnect: true, Enabled: true, MaxClients: 2,
	}
	l.Close()
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	t.Cleanup(e.StopAll)
	if err := e.StartTunnel(t.Context(), host, rule, LoopbackOnly); err != nil {
		t.Fatal(err)
	}
	return e, rule
}

func TestListenerRecovery(t *testing.T) {
	e, host, rule, accepted := recoveryFixture(t)
	key := host.TunnelKey(rule.ID)
	original := e.Proxy(key)
	address := ListenerFor(host.Host, rule).Address()
	client := dynamicClient(t, address)
	if !original.SetPaused(true) {
		t.Fatal("pause failed")
	}
	(<-accepted).Close()
	waiting := waitStatus(t, e, key, StatusRetrying)
	if waiting.Attempt != 1 || waiting.RetryAt.IsZero() || !waiting.Status.Busy() {
		t.Fatal("missing countdown")
	}
	if err := client.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, client); errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("client still attached")
	}
	other := rule
	other.ID = "competing"
	if err := e.StartTunnel(t.Context(), host, other, LoopbackOnly); err == nil {
		t.Fatal("lost reservation during backoff")
	}
	if !e.RetryNow(key) {
		t.Fatal("failed to accelerate countdown")
	}
	restarted := waitStatus(t, e, key, StatusActive)
	current := e.Proxy(key)
	if current == nil || current == original || e.StopProxy(original) || e.RetryNow(key) ||
		!restarted.Paused || restarted.ActiveConns != 0 || restarted.Attempt != 1 {
		t.Fatal("stale handle or lost pause")
	}
	if s, _ := current.Snapshot(false); s.MaxClients != 2 {
		t.Fatal("lost admission policy")
	}
	current.SetPaused(false)
	c := dynamicClient(t, address)
	req := append([]byte{5, 1, 0, 3, 12}, []byte("echo.invalid")...)
	c.Write(append(req, 0, 80, 'o', 'k'))
	readReply(t, c, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0, 'o', 'k'})
	(<-accepted).Close()
	if rt := waitStatus(t, e, key, StatusRetrying); rt.Attempt != 2 {
		t.Fatal("flap reset budget")
	}
	if err := e.StopTunnel(key); err != nil {
		t.Fatal(err)
	}
	if e.RetryNow(key) || e.GetRuntimeInfo(key).Status != StatusStopped {
		t.Fatal("stop revived retry")
	}
	if err := e.StartTunnel(t.Context(), host, rule, LoopbackOnly); err != nil {
		t.Fatal(err)
	}
	if rt := e.GetRuntimeInfo(key); rt.Attempt != 0 || rt.Paused {
		t.Fatal("reused old state")
	}
}

func TestRecoveryStopsOnChangedTrust(t *testing.T) {
	e, host, rule, accepted := recoveryFixture(t)
	key := host.TunnelKey(rule.ID)
	(<-accepted).Close()
	waitStatus(t, e, key, StatusRetrying)
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".ssh", "known_hosts")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if !e.RetryNow(key) {
		t.Fatal("no retry")
	}
	rt := waitStatus(t, e, key, StatusError)
	if rt.Attempt != 1 || e.RetryNow(key) || !strings.Contains(rt.LastError, "trust") {
		t.Fatal("host verification did not stop retries", rt)
	}
	assert, err := os.ReadFile(path)
	if err != nil || len(assert) != 0 {
		t.Fatal("background trust write")
	}
}

func TestRecoveryFlappingLimit(t *testing.T) {
	e, host, rule, accepted := recoveryFixture(t)
	key := host.TunnelKey(rule.ID)
	for i := 1; i <= RetryLimit; i++ {
		(<-accepted).Close()
		if rt := waitStatus(t, e, key, StatusRetrying); rt.Attempt != i {
			t.Fatal("wrong countdown", rt)
		}
		if !e.RetryNow(key) {
			t.Fatal("missing countdown")
		}
		waitStatus(t, e, key, StatusActive)
	}
	(<-accepted).Close()
	rt := waitStatus(t, e, key, StatusError)
	if !strings.Contains(rt.LastError, "exhausted") || e.RetryNow(key) {
		t.Fatal(rt)
	}
}

func TestRecoveryTimersAndStaleOwners(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := &Engine{tunnels: make(map[string]*activeTunnel)}
		defer e.StopAll()
		rule := config.TunnelConfig{Type: config.TunnelTypeDynamic, BindPort: 1080}
		bind := ListenerFor("", rule)
		parent, cancel := context.WithCancel(t.Context())
		defer cancel()
		plan := &recovery{parent: parent, key: "k"}
		old, err := e.reserve(parent, "k", bind, rule, LoopbackOnly)
		if err != nil {
			t.Fatal(err)
		}
		old.cancel()
		for i := 1; i <= RetryLimit; i++ {
			start := time.Now()
			next := e.schedule(old, plan, i)
			if !next.waitForRetry() {
				t.Fatal("clock failed")
			}
			maximum := min(30*time.Second, time.Second<<i)
			if elapsed := time.Since(start); elapsed < maximum*4/5 || elapsed > maximum {
				t.Fatal("unbounded backoff", elapsed)
			}
			next.cancel()
			old = next
		}
		next := e.schedule(old, plan, 1)
		go next.waitForRetry()
		synctest.Wait()
		e.StopAll()
		replacement, err := e.reserve(parent, "k", bind, rule, LoopbackOnly)
		if err != nil {
			t.Fatal(err)
		}
		if e.schedule(next, plan, 2) != nil || e.tunnels["k"] != replacement {
			t.Fatal("obsolete retry stole route")
		}
		waiting := e.schedule(replacement, plan, 1)
		replacement.cancel()
		cancel()
		if waiting.waitForRetry() || e.RetryNow("k") {
			t.Fatal("survived parent cancellation")
		}
	})
}

func TestRecoveryRejectsChangedUpstream(t *testing.T) {
	e, host, rule, accepted := recoveryFixture(t)
	key := host.TunnelKey(rule.ID)
	(<-accepted).Close()
	waitStatus(t, e, key, StatusRetrying)
	store, err := config.LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.SaveProfile(config.Upstream{
		Name: "test", Kind: config.SOCKS5, Host: "127.0.0.1", Port: 1080,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Assign(host, id); err != nil {
		t.Fatal(err)
	}
	e.RetryNow(key)
	rt := waitStatus(t, e, key, StatusError)
	if rt.Attempt != 1 || !strings.Contains(rt.LastError, "Proxy settings changed") {
		t.Fatal("did not reject changed proxy before dial", rt)
	}
}
