package tunnel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	sshclient "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// Busy reports whether a route owns a reservation, including during recovery.
func (s Status) Busy() bool {
	return s == StatusStarting || s == StatusActive || s == StatusRetrying
}

// StartOptions supplies a foreground prompt and the source of saved profiles.
// Recovery never retains the prompt or uses it to answer a challenge.
// Events is an optional, best-effort channel owned by the UI for its lifetime.
type StartOptions struct {
	Prompt sshclient.Prompt
	Store  config.Storage
	Events chan<- RecoveryEvent
}

// StartTunnel starts a single native forward with no interactive prompt.
func (e *Engine) StartTunnel(
	parent context.Context, c config.SSHConnection, t config.TunnelConfig, policy StartPolicy,
) error {
	return e.StartTunnelWithOptions(parent, c, t, policy, StartOptions{})
}

// StartTunnelWithOptions reserves a binding and starts its initial transport.
// Only an established listener is eligible for subsequent recovery.
func (e *Engine) StartTunnelWithOptions(
	parent context.Context, c config.SSHConnection, t config.TunnelConfig,
	policy StartPolicy, options StartOptions,
) error {
	if t.Type != config.TunnelTypeLocal && t.Type != config.TunnelTypeRemote &&
		t.Type != config.TunnelTypeDynamic {
		return errors.New("unknown tunnel type")
	}
	if err := t.ValidateAccess(); err != nil {
		return err
	}
	key := c.TunnelKey(t.ID)
	bind := ListenerFor(c.Host, t)
	at, err := e.reserve(parent, key, bind, t, policy)
	if err != nil || at == nil {
		return err
	}
	if err := at.open(at.ctx, c, options.Prompt, nil); err != nil {
		at.fail(err.Error())
		return err
	}
	var plan *recovery
	if t.Reconnect && !bind.RequiresApproval() {
		if reload := config.RecoverySource(options.Store, c, t); reload != nil {
			plan = &recovery{
				parent: parent, key: key, reload: reload,
				route: at.sshClient.RecoveryRoute(), events: options.Events,
			}
		}
	}
	e.serve(parent, at, plan)
	return nil
}

// open publishes the transport and socket together. A stop racing either
// the dial or a remote bind cancels both before they can become visible.
func (at *activeTunnel) open(
	ctx context.Context, c config.SSHConnection,
	prompt sshclient.Prompt, route *sshclient.RecoveryRoute,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t := at.config
	addr := at.bind.Address()
	if t.Type != config.TunnelTypeRemote {
		if check := CheckLocalPort(at.bind.host, at.bind.port); !check.Available {
			return fmt.Errorf("cannot bind %s: %w", addr, check.Error)
		}
	}
	if t.ProxyRef != "" {
		password, err := c.ProxyPassword(t)
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		at.proxy.auth = newProxyAuth(t.ProxyUser, password)
	}
	var client *sshclient.Client
	var err error
	if route == nil {
		client, err = sshclient.NewClientContext(sshclient.WithPrompt(ctx, prompt), c)
	} else {
		client, err = route.Reconnect(ctx, c)
	}
	if err != nil {
		return fmt.Errorf("SSH connection failed: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { client.Close() })
	var listener net.Listener
	if t.Type == config.TunnelTypeRemote {
		listener, err = client.SSHClient().Listen("tcp", addr)
	} else {
		listener, err = net.Listen("tcp", addr)
	}
	stop()
	if err != nil {
		client.Close()
		return fmt.Errorf("cannot bind %s: %w", addr, err)
	}
	at.mu.Lock()
	if ctx.Err() != nil {
		at.mu.Unlock()
		client.Close()
		listener.Close()
		return ctx.Err()
	}
	at.listener, at.sshClient = listener, client
	at.status, at.startedAt = StatusActive, time.Now()
	at.record()
	at.mu.Unlock()
	return nil
}

func (at *activeTunnel) fail(message string) {
	at.mu.Lock()
	defer at.mu.Unlock()
	if at.ctx.Err() != nil {
		at.status = StatusStopped
	} else {
		at.status, at.lastError = StatusError, message
		at.record()
	}
	at.cancel()
}

func (e *Engine) serve(parent context.Context, at *activeTunnel, plan *recovery) {
	stop := context.AfterFunc(parent, at.stop)
	go e.trackTraffic(at)
	go func() {
		switch at.config.Type {
		case config.TunnelTypeLocal:
			e.runLocalForward(at.ctx, at)
		case config.TunnelTypeRemote:
			e.runRemoteForward(at.ctx, at)
		case config.TunnelTypeDynamic:
			e.runDynamicForward(at)
		}
		// If Accept failed first, also release the waiter below.
		if at.ctx.Err() == nil {
			at.sshClient.Close()
		}
	}()
	go func() {
		err := at.sshClient.SSHClient().Wait()
		stop()
		if at.ctx.Err() != nil {
			at.stop()
			return
		}
		at.cancel()
		at.stopStreams()
		if plan != nil && sshclient.TransportLost(err) {
			e.recoverListener(at, plan)
			return
		}
		message := "SSH transport or listener closed unexpectedly"
		if at.bind.RequiresApproval() {
			message = "Disconnected. Review network access before restarting."
		}
		at.end(message)
	}()
}
