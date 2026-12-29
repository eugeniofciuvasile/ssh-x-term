package tunnel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// Binding identifies a TCP listener by network location, address and port.
// A blank server is this computer. Remote bindings are scoped by SSH host.
type Binding struct {
	server string
	host   string
	port   int
}

// ListenerFor describes where a forward will listen without probing the network.
// Pin localhost to a literal loopback address so policy and the bind agree.
func ListenerFor(server string, t config.TunnelConfig) Binding {
	b := Binding{host: canonicalHost(t.BindHost), port: t.BindPort}
	if b.host == "" || b.host == "localhost" {
		b.host = "127.0.0.1"
	}
	if t.Type == config.TunnelTypeRemote {
		b.server = "remote:" + canonicalHost(server)
	}
	return b
}

func canonicalHost(host string) string {
	name := strings.Trim(strings.TrimSpace(host), "[]")
	if ip, err := netip.ParseAddr(name); err == nil {
		return ip.Unmap().String()
	}
	return strings.TrimSuffix(strings.ToLower(name), ".")
}

// Address returns the socket address used by the forwarding engine.
func (b Binding) Address() string { return net.JoinHostPort(b.host, strconv.Itoa(b.port)) }

// RequiresApproval reports whether a bind could accept traffic from another
// machine. Never assume a hostname resolves exclusively to loopback.
func (b Binding) RequiresApproval() bool {
	ip, err := netip.ParseAddr(b.host)
	return err != nil || !ip.IsLoopback()
}

// Overlaps treats an IPv6 wildcard conservatively since it may also bind IPv4.
// A hostname is compared literally. The operating system or SSH server makes
// the final decision about aliases and bind policy.
func (b Binding) Overlaps(other Binding) bool {
	if b.server != other.server || b.port != other.port {
		return false
	}
	if b.host == other.host || b.host == "::" || other.host == "::" {
		return true
	}
	a, errA := netip.ParseAddr(b.host)
	z, errB := netip.ParseAddr(other.host)
	if errA != nil || errB != nil {
		return a.IsUnspecified() || z.IsUnspecified()
	}
	return a.Is4() == z.Is4() && (a.IsUnspecified() || z.IsUnspecified())
}

// StartPolicy applies only to a single start request. It is never persisted.
type StartPolicy uint8

const (
	// LoopbackOnly is mandatory for automatic starts.
	LoopbackOnly StartPolicy = iota
	// ApprovedOnce follows an explicit review of this listener's address.
	ApprovedOnce
)

// ErrApprovalRequired prevents exposed listeners from starting unattended.
var ErrApprovalRequired = errors.New("this listener requires confirmation in Tunnels")

// reserve makes checking for conflicts and claiming the address one operation.
// A repeated start of an already running definition is idempotent.
func (e *Engine) reserve(
	ctx context.Context,
	key string,
	bind Binding,
	t config.TunnelConfig,
	policy StartPolicy,
) (*activeTunnel, error) {
	if bind.port < 1 || bind.port > 65535 {
		return nil, errors.New("listener port must be between 1 and 65535")
	}
	if bind.RequiresApproval() && policy != ApprovedOnce {
		return nil, ErrApprovalRequired
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for id, current := range e.tunnels {
		current.mu.RLock()
		busy := current.status.Busy()
		current.mu.RUnlock()
		if !busy {
			continue
		}
		if id == key {
			if current.config == t && current.bind == bind {
				return nil, nil
			}
			return nil, errors.New("stop this tunnel before changing its route")
		}
		if current.bind.Overlaps(bind) {
			return nil, fmt.Errorf("listener %s overlaps another active tunnel", bind.Address())
		}
	}
	at := newInstance(ctx, key, bind, t)
	at.log = &e.activity
	at.record()
	e.tunnels[key] = at
	return at, nil
}

func newInstance(
	ctx context.Context, key string, bind Binding, t config.TunnelConfig,
) *activeTunnel {
	ctx, cancel := context.WithCancel(ctx)
	at := &activeTunnel{
		key: key, config: t, bind: bind, status: StatusStarting, ctx: ctx, cancel: cancel,
	}
	if t.Type == config.TunnelTypeDynamic {
		at.proxy = newProxy(ctx, key, bind.Address())
		at.proxy.limit = t.MaxClients
	}
	return at
}

// StopForRestart retires only the approved running loopback generation.
// A replaced, paused or exposed listener requires a new operator decision.
func (e *Engine) StopForRestart(key string, started time.Time) bool {
	e.mu.Lock()
	at := e.tunnels[key]
	if at == nil {
		e.mu.Unlock()
		return false
	}
	at.mu.RLock()
	ready := at.status == StatusActive && at.startedAt == started && at.ctx.Err() == nil &&
		!at.bind.RequiresApproval() && !at.proxy.isPaused()
	at.mu.RUnlock()
	if ready {
		delete(e.tunnels, key)
	}
	e.mu.Unlock()
	if ready {
		at.stop()
	}
	return ready
}
