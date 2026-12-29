package ssh

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// RecoveryRoute binds a future non-interactive attempt to the upstream
// selected for the working transport. The zero value means direct access.
type RecoveryRoute struct{ upstream config.Upstream }

type recoveryKey struct{}

// RecoveryRoute returns the network choice without keeping the transport alive.
func (c *Client) RecoveryRoute() RecoveryRoute { return c.route }

// Reconnect makes one attempt per hop. The listener owns the retry budget.
func (r RecoveryRoute) Reconnect(ctx context.Context, c config.SSHConnection) (*Client, error) {
	return NewClientContext(context.WithValue(ctx, recoveryKey{}, r), c)
}

// ErrRouteChanged prevents silently bypassing or replacing an approved proxy.
var ErrRouteChanged = errors.New("upstream route changed. Review the proxy before restarting")

type dialFailure struct{ cause error }

func (e *dialFailure) Error() string { return e.cause.Error() }
func (e *dialFailure) Unwrap() error { return e.cause }

// RetryableDial only permits network failures during transport establishment.
// Timeouts during TLS, SSH verification, login and binding are terminal.
func RetryableDial(err error) bool {
	var failure *dialFailure
	return errors.As(err, &failure) && TransportLost(failure.cause)
}

// TransportLost classifies an already established transport's termination.
// Explicit server disconnects and unrecognized protocol errors stay terminal.
func TransportLost(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	var lookup *net.DNSError
	if errors.As(err, &lookup) {
		return lookup.IsTimeout || lookup.IsTemporary
	}
	var network net.Error
	if errors.As(err, &network) && network.Timeout() {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, net.ErrClosed) {
		return true
	}
	for _, cause := range transientSocketErrors {
		if errors.Is(err, cause) {
			return true
		}
	}
	return false
}
