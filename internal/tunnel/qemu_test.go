//go:build sxtvm && linux

package tunnel

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// TestQEMU uses only the disposable fixture prepared by scripts/test-qemu.py.
func TestQEMU(t *testing.T) {
	home := os.Getenv("HOME")
	if !strings.HasPrefix(home, "/tmp/sxt-vm-") || os.Getenv("SXT_TEST_VM") != home {
		t.Fatal("run with scripts/test-qemu.py")
	}
	store, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	host, err := store.Resolve("vm", "")
	if err != nil || host.Host != "127.0.0.1" || host.Username != "sxt" {
		t.Fatal("expected an isolated test alias", err)
	}
	t.Run("wrong-host-key", func(t *testing.T) {
		other, err := os.ReadFile(filepath.Join(home, ".ssh", "client.pub"))
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "known_hosts")
		entry := fmt.Sprintf("[127.0.0.1]:%d %s", host.Port, other)
		if err := os.WriteFile(file, []byte(entry), 0600); err != nil {
			t.Fatal(err)
		}
		bad := host
		opts := *host.Options
		opts.KnownHosts = []string{file}
		bad.Options = &opts
		client, err := transport.NewClientContext(t.Context(), bad)
		if client != nil {
			client.Close()
			t.Fatal("connected with wrong host key")
		}
		var mismatch *knownhosts.KeyError
		if !errors.As(err, &mismatch) || len(mismatch.Want) == 0 {
			t.Fatalf("expected a host key mismatch, got %v", err)
		}
	})
	for _, alias := range []string{"vm", "nested"} {
		t.Run("shell-"+alias, func(t *testing.T) {
			c, err := store.Resolve(alias, "")
			if err != nil {
				t.Fatal(err)
			}
			if alias == "nested" && len(c.Options.Jumps) != 1 {
				t.Fatal("missing jump")
			}
			client, err := transport.NewClientContext(t.Context(), c)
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
				t.Fatal("unexpected guest", err)
			}
		})
	}
	t.Run("SFTP", func(t *testing.T) {
		client, err := transport.NewSFTPClientContext(t.Context(), host)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		dir := t.TempDir()
		src, dst := filepath.Join(dir, "source"), filepath.Join(dir, "received")
		data := bytes.Repeat([]byte("SXT test\x00"), 32768)
		if err := os.WriteFile(src, data, 0600); err != nil {
			t.Fatal(err)
		}
		const remote = "roundtrip.bin"
		if err := client.Transfer(t.Context(), true, src, remote, nil); err != nil {
			t.Fatal(err)
		}
		if err := client.Transfer(t.Context(), true, src, remote, nil); err == nil {
			t.Fatal("overwrote a remote file")
		}
		if err := client.Transfer(t.Context(), false, dst, remote, nil); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(dst)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal("SFTP contents differ", err)
		}
		if err := client.DeleteFile(remote, false); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("forwards", func(t *testing.T) { checkVMForwards(t, host, false) })
	t.Run("listener-recovery", func(t *testing.T) { checkVMForwards(t, host, true) })
	for _, kind := range []string{config.SOCKS5, config.HTTPConnect} {
		t.Run("upstream-"+kind, func(t *testing.T) { checkVMUpstream(t, store, host, kind) })
	}
	t.Run("protected-SOCKS5", func(t *testing.T) {
		e, id, addr := startProtectedListener(t, host, 1, true)
		old := e.Proxy(id)
		dropTransport(t, e, id)
		if !e.RetryNow(id) {
			t.Fatal("proxy countdown missing")
		}
		waitStatus(t, e, id, StatusActive)
		p := e.Proxy(id)
		if old == p || e.StopProxy(old) {
			t.Fatal("old proxy retained ownership")
		}
		anonymous := proxySocket(t, addr)
		anonymous.Write([]byte{5, 1, 0})
		readReply(t, anonymous, []byte{5, 255})
		waitClients(t, p, 0)
		proxyLogin(t, proxySocket(t, addr), "wrong", 1)
		waitClients(t, p, 0)
		client := proxySocket(t, addr)
		proxyLogin(t, client, "fixture-secret", 0)
		request := append([]byte{5, 1, 0, 3, 12}, []byte("echo.vm.test")...)
		if _, err := client.Write(append(request, 0, 22)); err != nil {
			t.Fatal(err)
		}
		readReply(t, client, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		readReply(t, client, []byte("SSH-2.0-OpenSSH"))
		overflow := proxySocket(t, addr)
		if n, err := overflow.Read(make([]byte, 1)); n != 0 || err == nil || timeoutError(err) {
			t.Fatal("proxy did not enforce capacity")
		}
	})
	t.Run("SOCKS5", func(t *testing.T) {
		e, rule := startRecoverable(t, host)
		e.ConfigureMetrics(time.Minute, true)
		id := host.TunnelKey(rule.ID)
		p := e.Proxy(id)
		addr := ListenerFor(host.Host, rule).Address()
		request := func(port byte, code byte) net.Conn {
			c := dynamicClient(t, addr)
			buf := append([]byte{5, 1, 0, 3, 12}, []byte("echo.vm.test")...)
			if _, err := c.Write(append(buf, 0, port)); err != nil {
				t.Fatal(err)
			}
			readReply(t, c, []byte{5, code, 0, 1, 0, 0, 0, 0, 0, 0})
			return c
		}
		request(23, 1).Close() // Denied by the guest's PermitOpen policy.
		waitClients(t, p, 0)
		first := request(22, 0)
		second := dynamicClient(t, addr)
		if _, err := second.Write([]byte{5, 1, 0, 1, 127, 0, 0, 1, 0, 22}); err != nil {
			t.Fatal(err)
		}
		readReply(t, second, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		readReply(t, first, []byte("SSH-2.0-OpenSSH"))
		clients := waitClients(t, p, 2)
		revealed, ok := p.Snapshot(true)
		if !ok || revealed.Clients[0].Destination == revealed.Clients[1].Destination {
			t.Fatal("expected distinct client destinations")
		}
		var oldest uint64
		for _, c := range clients {
			if c.Destination != "" {
				t.Fatal("unmasked client")
			}
			if oldest == 0 || c.ID < oldest {
				oldest = c.ID
			}
		}
		if !p.SetPaused(true) || !p.Disconnect(oldest) {
			t.Fatal("control failed")
		}
		if _, err := io.Copy(io.Discard, first); os.IsTimeout(err) {
			t.Fatal("disconnect blocked")
		}
		readReply(t, second, []byte("SSH-2.0-OpenSSH"))
		checkGatewayMetrics(t, e, id)
		if rt := e.GetRuntimeInfo(id); rt.ActiveConns != 1 || !rt.Paused || rt.BytesOut < 30 {
			t.Fatal("lost running client or reply counters")
		}
		dropTransport(t, e, id)
		if _, err := io.Copy(io.Discard, second); os.IsTimeout(err) {
			t.Fatal("second client survived transport loss")
		}
		e.RetryNow(id)
		if rt := waitStatus(t, e, id, StatusActive); !rt.Paused || rt.ActiveConns != 0 {
			t.Fatal("proxy resumed admission or retained old clients")
		}
		p = e.Proxy(id)
		if !p.SetPaused(false) {
			t.Fatal("resume failed")
		}
		readReply(t, request(22, 0), []byte("SSH-2.0-OpenSSH"))
		if !e.StopProxy(p) {
			t.Fatal("proxy stop failed")
		}
	})
}

func checkVMForwards(t *testing.T, host config.SSHConnection, reconnect bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	defer e.StopAll()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	remote := config.TunnelConfig{
		ID: "reverse", Type: config.TunnelTypeRemote, BindPort: 22080, Reconnect: reconnect,
		TargetHost: "127.0.0.1", TargetPort: port,
	}
	if err := e.StartTunnel(ctx, host, remote, LoopbackOnly); err != nil {
		t.Fatal(err)
	}
	// Go through a local forward to the guest's reverse listener, then
	// return to a host-only service on an ephemeral port.
	local := config.TunnelConfig{
		ID: "local", Type: config.TunnelTypeLocal, Reconnect: reconnect,
		BindPort:   FindNextAvailablePort("127.0.0.1", 22081),
		TargetHost: "127.0.0.1", TargetPort: 22080,
	}
	if err := e.StartTunnel(ctx, host, local, LoopbackOnly); err != nil {
		t.Fatal(err)
	}
	roundTripForward(t, l, local.BindPort)
	if reconnect {
		e.ConfigureMetrics(time.Minute, true)
		for _, rule := range []config.TunnelConfig{remote, local} {
			key := host.TunnelKey(rule.ID)
			checkGatewayMetrics(t, e, key)
			if rt := e.GetRuntimeInfo(key); rt.BytesIn != 7 || rt.BytesOut != 8 {
				t.Fatal("expected 7 request and 8 reply bytes", rt.BytesIn, rt.BytesOut)
			}
			dropTransport(t, e, host.TunnelKey(rule.ID))
		}
		for _, rule := range []config.TunnelConfig{remote, local} {
			rt := waitStatus(t, e, host.TunnelKey(rule.ID), StatusActive)
			if rt.Attempt != 1 {
				t.Fatal("did not recover in one attempt")
			}
		}
		roundTripForward(t, l, local.BindPort)
	}
}

// Drop only the underlying SSH transport. Keep the listener's parent alive.
func dropTransport(t *testing.T, e *Engine, key string) {
	t.Helper()
	e.mu.RLock()
	at := e.tunnels[key]
	e.mu.RUnlock()
	at.sshClient.Close()
	waitStatus(t, e, key, StatusRetrying)
}

func roundTripForward(t *testing.T, l net.Listener, port int) {
	t.Helper()
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	until := time.Now().Add(5 * time.Second)
	l.(*net.TCPListener).SetDeadline(until)
	c.SetDeadline(until)
	peer, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	peer.SetDeadline(until)
	if _, err := c.Write([]byte("request")); err != nil {
		t.Fatal(err)
	}
	readReply(t, peer, []byte("request"))
	if _, err := peer.Write([]byte("response")); err != nil {
		t.Fatal(err)
	}
	readReply(t, c, []byte("response"))
}
