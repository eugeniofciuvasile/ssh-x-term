package tunnel

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func echoEndpoint(t *testing.T) (config.SSHConnection, net.Listener, *ssh.ServerConfig) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SSH_AUTH_SOCK", "")
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	server := &ssh.ServerConfig{NoClientAuth: true}
	server.AddHostKey(signer)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0700); err != nil {
		t.Fatal(err)
	}
	record := knownhosts.Line([]string{listener.Addr().String()}, signer.PublicKey())
	path := filepath.Join(home, ".ssh", "known_hosts")
	if err := os.WriteFile(path, []byte(record+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	host := config.SSHConnection{
		ID: "gateway", Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port,
		Username: "tester", UsePassword: true,
	}
	return host, listener, server
}

// The gateway echoes only a fixed synthetic service. It never dials a network
// destination. A second channel deliberately leaves its open request pending.
func dynamicGateway(t *testing.T) (config.SSHConnection, <-chan net.Conn, <-chan struct{}) {
	t.Helper()
	host, listener, server := echoEndpoint(t)
	accepted := make(chan net.Conn, 1)
	waiting := make(chan struct{}, 1)
	go func() {
		for {
			raw, err := listener.Accept()
			if err != nil {
				return
			}
			select {
			case accepted <- raw:
			case <-t.Context().Done():
				raw.Close()
				return
			}
			go serveEchoGateway(raw, server, waiting)
		}
	}()
	return host, accepted, waiting
}

func serveEchoGateway(raw net.Conn, server *ssh.ServerConfig, waiting chan<- struct{}) {
	defer raw.Close()
	raw.SetDeadline(time.Now().Add(15 * time.Second))
	conn, channels, reqs, err := ssh.NewServerConn(raw, server)
	if err != nil {
		return
	}
	defer conn.Close()
	go ssh.DiscardRequests(reqs)
	for request := range channels {
		var addr struct {
			Host       string
			Port       uint32
			Origin     string
			OriginPort uint32
		}
		if request.ChannelType() != "direct-tcpip" ||
			ssh.Unmarshal(request.ExtraData(), &addr) != nil ||
			addr.Host != "echo.invalid" || (addr.Port != 80 && addr.Port != 81) {
			request.Reject(ssh.Prohibited, "unexpected destination")
			continue
		}
		if addr.Port == 81 {
			waiting <- struct{}{}
			continue
		}
		ch, requests, err := request.Accept()
		if err != nil {
			return
		}
		go ssh.DiscardRequests(requests)
		go func() {
			defer ch.Close()
			io.Copy(ch, ch)
		}()
	}
}

func startDynamic(t *testing.T, host config.SSHConnection) (*Engine, string, *activeTunnel) {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	t.Cleanup(e.StopAll)
	rule := config.TunnelConfig{ID: "dynamic", Type: config.TunnelTypeDynamic, BindPort: port}
	if err := e.StartTunnel(t.Context(), host, rule, LoopbackOnly); err != nil {
		t.Fatal(err)
	}
	id := host.TunnelKey(rule.ID)
	return e, id, e.tunnels[id]
}

func dynamicClient(t *testing.T, address string) net.Conn {
	t.Helper()
	c, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte{5, 1, 0}); err != nil {
		t.Fatal(err)
	}
	readReply(t, c, []byte{5, 0})
	return c
}

func readReply(t *testing.T, c net.Conn, want []byte) {
	t.Helper()
	got := make([]byte, len(want))
	if _, err := io.ReadFull(c, got); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x (%v)", got, want, err)
	}
}

func TestDynamicListenerLifecycle(t *testing.T) {
	for _, action := range []string{"stop", "gateway loss"} {
		t.Run(action, func(t *testing.T) {
			host, accepted, waiting := dynamicGateway(t)
			e, id, at := startDynamic(t, host)
			address := at.listener.Addr().String()
			request := append([]byte{5, 1, 0, 3, 12}, []byte("echo.invalid")...)
			blocked := dynamicClient(t, address)
			if _, err := blocked.Write(append(request, 0, 81)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-waiting:
			case <-time.After(3 * time.Second):
				t.Fatal("gateway never saw the requested hostname")
			}
			partial := dynamicClient(t, address)
			if _, err := partial.Write([]byte{5, 1}); err != nil {
				t.Fatal(err)
			}

			// Pipelined payload must not be discarded by the handshake parser.
			active := dynamicClient(t, address)
			frame := append(request, 0, 80, 'p', 'i', 'n', 'g')
			if _, err := active.Write(frame); err != nil {
				t.Fatal(err)
			}
			readReply(t, active, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
			readReply(t, active, []byte("ping"))
			rt := e.GetRuntimeInfo(id)
			if rt.ActiveConns != 3 || rt.BytesIn != 4 || rt.BytesOut != 4 {
				t.Fatalf("unexpected stream counts %+v", rt)
			}
			if action == "stop" {
				if err := e.StopTunnel(id); err != nil {
					t.Fatal(err)
				}
			} else {
				(<-accepted).Close()
			}
			for _, c := range []net.Conn{partial, active, blocked} {
				if err := c.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
					t.Fatal(err)
				}
				if _, err := io.Copy(io.Discard, c); errors.Is(err, os.ErrDeadlineExceeded) {
					t.Fatal("client still blocked")
				}
			}
			until := time.Now().Add(2 * time.Second)
			for atomic.LoadInt64(&at.activeConns) != 0 || at.ctx.Err() == nil {
				if time.Now().After(until) {
					t.Fatal("handler outlived listener")
				}
				time.Sleep(time.Millisecond)
			}
			if action == "gateway loss" {
				rt := waitStatus(t, e, id, StatusError)
				if rt.Attempt != 0 || e.RetryNow(id) {
					t.Fatal("automatic recovery was not enabled")
				}
			}
			rebound, err := net.Listen("tcp4", address)
			if err != nil {
				t.Fatal("listener still bound", err)
			}
			rebound.Close()
		})
	}
}
