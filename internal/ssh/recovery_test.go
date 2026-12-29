package ssh

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestRecoveryJumpDial(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SSH_AUTH_SOCK", "")
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	hop := config.SSHConnection{
		Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port,
		HostPattern: "gateway", Username: "test", UsePassword: true,
	}
	listener.Close()
	target := config.SSHConnection{
		Host: "app.invalid", Port: 22,
		Options: &config.SSHOptions{Jumps: []config.SSHConnection{hop}},
	}
	if _, err := (RecoveryRoute{}).Reconnect(t.Context(), target); !RetryableDial(err) {
		t.Fatal("lost TCP refusal while wrapping jump error", err)
	}
}

func TestRecoveryFailurePolicy(t *testing.T) {
	for _, err := range []error{io.EOF, net.ErrClosed, context.DeadlineExceeded} {
		if !TransportLost(err) || !RetryableDial(&dialFailure{err}) || RetryableDial(err) {
			t.Fatal("failure must be scoped to a dial or established transport", err)
		}
	}
	for _, err := range []error{
		context.Canceled, &net.DNSError{IsNotFound: true}, errors.New("login denied"),
	} {
		if TransportLost(err) || RetryableDial(&dialFailure{err}) {
			t.Fatal("retried a permanent failure", err)
		}
	}
}
