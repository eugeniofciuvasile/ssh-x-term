package ssh

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestDialRetryCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	dial := func(context.Context, string, string) (net.Conn, error) {
		calls++
		cancel()
		return nil, errors.New("offline")
	}
	_, err := dialTransport(ctx, dial, &config.SSHOptions{ConnectionAttempts: 3}, "fixture")
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal("retry after cancel", err)
	}
}

func TestPromptPausesNetworkTimeout(t *testing.T) {
	ctx := WithPrompt(t.Context(), func(ctx context.Context, _ Challenge) ([]string, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(60 * time.Millisecond):
			return []string{"test"}, nil
		}
	})
	ctx, abort := context.WithCancelCause(ctx)
	defer abort(nil)
	timeout := 30 * time.Millisecond
	timer := time.AfterFunc(timeout, func() { abort(context.DeadlineExceeded) })
	defer timer.Stop()
	ask := endpointPrompt(ctx, config.SSHConnection{}, false, timer, timeout, abort)
	if _, err := ask(ctx, Challenge{Questions: []string{"Test"}}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
		if !errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
			t.Fatal("wrong timeout")
		}
	case <-time.After(time.Second):
		t.Fatal("timer did not resume")
	}
}
