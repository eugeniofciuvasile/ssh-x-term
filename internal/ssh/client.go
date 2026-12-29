package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// Client owns the final transport and any private jump connections used to reach it.
type Client struct {
	route RecoveryRoute
	conn  *ssh.Client
	jumps []*ssh.Client
}

// NewClient verifies and authenticates a destination and its configured jump hosts.
func NewClient(c config.SSHConnection) (*Client, error) {
	return NewClientContext(context.Background(), c)
}

// NewClientContext bounds the whole jump chain by ctx and applies the
// configured timeout to each dial and handshake. The caller owns a returned
// client independently of ctx and must close it when finished.
func NewClientContext(ctx context.Context, c config.SSHConnection) (*Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	diagnostic := diagnosticFrom(ctx)
	var chain []config.SSHConnection
	if c.Options != nil {
		if len(c.Options.Blocked) > 0 {
			return nil, fmt.Errorf("%s: %s", c.HostPattern, strings.Join(c.Options.Blocked, ", "))
		}
		chain = c.Options.Jumps
	}
	upstream, err := config.UpstreamFor(c)
	if err != nil {
		return nil, err
	}
	client := &Client{}
	if upstream != nil {
		client.route.upstream = *upstream
	}
	if wanted, ok := ctx.Value(recoveryKey{}).(RecoveryRoute); ok && wanted != client.route {
		return nil, ErrRouteChanged
	}
	for i, hop := range chain {
		diagnostic.endpointStart(i + 1)
		next, err := dialEndpoint(ctx, hop, client.conn, true, upstream)
		if err != nil {
			client.Close()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			diagnostic.jumpFailure(err)
			// A missing jump credential cannot be answered with a destination secret.
			var change *HostKeyChange
			if errors.As(err, &change) || RetryableDial(err) {
				return nil, fmt.Errorf("jump %s: %w", hop.HostPattern, err)
			}
			return nil, fmt.Errorf(
				"jump %s (%s@%s): %v",
				hop.HostPattern,
				hop.Username,
				hop.Host,
				err,
			)
		}
		if client.conn != nil {
			client.jumps = append(client.jumps, client.conn)
		}
		client.conn = next
	}
	diagnostic.endpointStart(0)
	target, err := dialEndpoint(ctx, c, client.conn, false, upstream)
	if err != nil {
		client.Close()
		return nil, err
	}
	if client.conn != nil {
		client.jumps = append(client.jumps, client.conn)
	}
	client.conn = target
	return client, nil
}

func dialEndpoint(
	ctx context.Context,
	c config.SSHConnection,
	parent *ssh.Client,
	jump bool,
	upstream *config.Upstream,
) (*ssh.Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	o := c.Options
	if o == nil {
		o = &config.SSHOptions{
			Network:         "tcp",
			ConnectTimeout:  10,
			PublicKeyAuth:   !c.UsePassword,
			PasswordAuth:    c.UsePassword,
			InteractiveAuth: true,
		}
		if c.KeyFile != "" {
			o.IdentityFiles = []string{c.KeyFile}
		}
	}
	if _, recovering := ctx.Value(recoveryKey{}).(RecoveryRoute); recovering {
		retry := *o
		retry.BatchMode, retry.ConnectionAttempts = true, 1
		o = &retry
	}
	if len(o.Blocked) > 0 {
		return nil, fmt.Errorf("unsupported SSH options: %s", strings.Join(o.Blocked, ", "))
	}
	diagnostic := diagnosticFrom(ctx)
	diagnostic.stage("Trust files")
	trust, err := hostVerifier(o)
	if err != nil {
		return nil, err
	}
	if c.ID != "" {
		pins, err := config.LoadHostPins()
		if err != nil {
			return nil, fmt.Errorf("read profile host fingerprints: %w", err)
		}
		trust.pin, err = pins.Get(c)
		if err != nil {
			return nil, err
		}
	}
	ctx, abort := context.WithCancelCause(ctx)
	defer abort(nil)
	var timer *time.Timer
	timeout := time.Duration(o.ConnectTimeout) * time.Second
	if timeout > 0 {
		timer = time.AfterFunc(timeout, func() { abort(context.DeadlineExceeded) })
		defer timer.Stop()
	}
	ask := endpointPrompt(ctx, c, jump, timer, timeout, abort)
	auth, cleanup := authMethods(ctx, c, o, ask)
	defer cleanup()
	// The SSH transport can retain its config for rekeying. Release callbacks
	// that captured credentials or a prompt owner when authentication ends.
	defer clear(auth)
	done := ctx.Done()
	if len(auth) == 0 {
		diagnostic.stage("Login policy")
		return nil, errors.New("no supported SSH authentication methods enabled")
	}
	addr := net.JoinHostPort(
		strings.TrimSuffix(strings.TrimPrefix(c.Host, "["), "]"),
		strconv.Itoa(c.Port),
	)
	cfg := &ssh.ClientConfig{
		User:              c.Username,
		HostKeyCallback:   diagnostic.verification(trust.verify),
		HostKeyAlgorithms: trust.algorithms(addr),
		Auth:              auth,
		AuthCallback: func(*ssh.ClientAuthContext) (ssh.AuthMethod, error) {
			select {
			case <-done:
				return nil, context.Canceled
			default:
				return nil, nil
			}
		},
	}
	var raw net.Conn
	switch {
	case parent != nil:
		diagnostic.stage("Jump channel")
		raw, err = dialTransport(ctx, parent.DialContext, o, addr)
	case upstream != nil:
		host, _, _ := net.SplitHostPort(addr)
		raw, err = dialUpstream(ctx, *upstream, o, host, c.Port)
	default:
		diagnostic.stage("SSH TCP")
		raw, err = dialTransport(ctx, (&net.Dialer{}).DialContext, o, addr)
	}
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", addr, err)
	}
	diagnostic.stage("SSH handshake")
	// SSH channel connections don't implement deadlines. Close the pending
	// connection on timeout, including during key exchange and authentication.
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	conn, chans, reqs, err := ssh.NewClientConn(raw, addr, cfg)
	if !stop() || ctx.Err() != nil {
		raw.Close()
		return nil, fmt.Errorf("SSH handshake %s: %w", addr, context.Cause(ctx))
	}
	if err != nil {
		return nil, fmt.Errorf("SSH handshake %s: %w", addr, err)
	}
	client := ssh.NewClient(conn, chans, reqs)
	if o.ServerAliveInterval > 0 {
		go keepAlive(
			client,
			time.Duration(o.ServerAliveInterval)*time.Second,
			o.ServerAliveCountMax,
		)
	}
	return client, nil
}

// Only repeat transport establishment. Verification and authentication run once.
func dialTransport(
	ctx context.Context,
	dial func(context.Context, string, string) (net.Conn, error),
	o *config.SSHOptions,
	addr string,
) (net.Conn, error) {
	for attempt := 1; ; attempt++ {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		raw, err := dial(ctx, o.Network, addr)
		if err == nil {
			return raw, nil
		}
		if attempt >= o.ConnectionAttempts {
			return nil, &dialFailure{err}
		}
		select {
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		case <-time.After(time.Second):
		}
	}
}

func keepAlive(c *ssh.Client, interval time.Duration, limit int) {
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			var timeout *time.Timer
			if limit > 0 {
				timeout = time.AfterFunc(interval*time.Duration(limit), func() { c.Close() })
			}
			_, _, err := c.SendRequest("keepalive@openssh.com", true, nil)
			if timeout != nil {
				timeout.Stop()
			}
			if err != nil {
				c.Close()
				return
			}
		}
	}
}

// Close releases the destination transport and its private jump connections.
func (c *Client) Close() error {
	var err error
	if c.conn != nil {
		err = c.conn.Close()
	}
	for i := len(c.jumps) - 1; i >= 0; i-- {
		err = errors.Join(err, c.jumps[i].Close())
	}
	return err
}

// NewSession opens a session channel on the authenticated endpoint.
func (c *Client) NewSession() (*ssh.Session, error) {
	if c.conn == nil {
		return nil, errors.New("SSH client not connected")
	}
	return c.conn.NewSession()
}

// SSHClient returns the underlying endpoint for forwarding operations.
func (c *Client) SSHClient() *ssh.Client { return c.conn }
