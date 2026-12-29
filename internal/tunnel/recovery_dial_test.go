package tunnel

import (
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"
)

// Hold the second handshake open so the test controls when the server
// goes offline, changes its login policy or sees a client cancellation.
func TestRecoveryDialFailures(t *testing.T) {
	for _, scenario := range []string{"offline", "cancel", "denied"} {
		t.Run(scenario, func(t *testing.T) {
			keyring.MockInit()
			host, listener, server := echoEndpoint(t)
			first := make(chan net.Conn, 1)
			go func() {
				raw, err := listener.Accept()
				if err == nil {
					first <- raw
					serveEchoGateway(raw, server, nil)
				}
			}()
			e, rule := startRecoverable(t, host)
			key := host.TunnelKey(rule.ID)
			raw := <-first
			if scenario == "offline" {
				listener.Close()
				raw.Close()
				checkOfflineBudget(t, e, key)
				return
			}
			if scenario == "denied" {
				if err := keyring.Set("ssh-x-term", host.CredentialKey(""), "test"); err != nil {
					t.Fatal(err)
				}
			}
			raw.Close()
			waitStatus(t, e, key, StatusRetrying)
			e.RetryNow(key)
			listener.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second))
			second, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer second.Close()
			second.SetDeadline(time.Now().Add(3 * time.Second))
			if scenario == "cancel" {
				e.StopAll()
				_, err := io.Copy(io.Discard, second)
				if errors.Is(err, os.ErrDeadlineExceeded) ||
					e.GetRuntimeInfo(key).Status != StatusStopped {
					t.Fatal("pending handshake survived cancellation")
				}
				return
			}

			reject := *server
			reject.NoClientAuth = false
			logins := 0
			reject.PasswordCallback = func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) {
				logins++
				return nil, errors.New("access denied")
			}
			if _, _, _, err := ssh.NewServerConn(second, &reject); err == nil {
				t.Fatal("unexpected login")
			}
			rt := waitStatus(t, e, key, StatusError)
			if logins != 1 || rt.Attempt != 1 || !strings.Contains(rt.LastError, "login") {
				t.Fatal("retried a login failure", rt)
			}
		})
	}
}

func checkOfflineBudget(t *testing.T, e *Engine, key string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for i := 1; i <= RetryLimit; i++ {
		for {
			rt := e.GetRuntimeInfo(key)
			if rt.Status == StatusRetrying && rt.Attempt == i && e.RetryNow(key) {
				break
			}
			if rt.Status == StatusError || time.Now().After(deadline) {
				t.Fatal("missing countdown", i, rt)
			}
			time.Sleep(time.Millisecond)
		}
	}
	rt := waitStatus(t, e, key, StatusError)
	if rt.Attempt != RetryLimit || !strings.Contains(rt.LastError, "exhausted") {
		t.Fatal("unbounded retry", rt)
	}
}
