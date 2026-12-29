package tunnel

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	sshclient "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// RetryLimit caps consecutive attempts, including manually accelerated retries.
const RetryLimit = 5

// RecoveryEvent identifies a state change by scoped route key, without
// forwarding credentials, server responses or application payloads.
type RecoveryEvent struct {
	Key     string
	Status  Status
	Attempt int
}

type recovery struct {
	events chan<- RecoveryEvent
	parent context.Context
	key    string
	reload config.TunnelSource
	route  sshclient.RecoveryRoute
}

// Status in the engine remains authoritative if the UI is slow or closed.
func (p *recovery) notify(at *activeTunnel, status Status) {
	select {
	case p.events <- RecoveryEvent{Key: p.key, Status: status, Attempt: at.attempt}:
	default:
	}
}

func (p *recovery) fail(at *activeTunnel, reason string) {
	at.end(reason)
	p.notify(at, StatusError)
}

// Use a 2, 4, 8, 16, 30 second ceiling. Jitter spreads reconnects across a
// group of listeners affected by the same outage.
func recoveryDelay(attempt int) time.Duration {
	ceiling := min(30*time.Second, time.Second<<attempt)
	return ceiling - ceiling/5 + rand.N(ceiling/5)
}

func (at *activeTunnel) end(reason string) {
	at.mu.Lock()
	defer at.mu.Unlock()
	if at.status != StatusStopped {
		at.status, at.lastError = StatusError, reason
		at.record()
		at.retryAt = time.Time{}
	}
	at.cancel()
}

// RetryNow wakes the current countdown without resetting its budget. It
// cannot start a stopped route or queue a second concurrent dial.
func (e *Engine) RetryNow(key string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	at := e.tunnels[key]
	if at == nil {
		return false
	}
	at.mu.RLock()
	defer at.mu.RUnlock()
	if at.status != StatusRetrying || at.ctx.Err() != nil {
		return false
	}
	select {
	case at.retryNow <- struct{}{}:
		return true
	default:
		return false
	}
}

// schedule replaces a retired generation only while it still owns the
// reservation. Detached clients and stale timers cannot affect a new route.
func (e *Engine) schedule(old *activeTunnel, plan *recovery, attempt int) *activeTunnel {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.tunnels[plan.key] != old || plan.parent.Err() != nil {
		return nil
	}
	next := newInstance(plan.parent, plan.key, old.bind, old.config)
	next.status = StatusRetrying
	next.attempt = attempt
	next.retryAt = time.Now().Add(recoveryDelay(attempt))
	next.retryNow = make(chan struct{}, 1)
	if next.proxy != nil {
		next.proxy.paused = old.proxy.isPaused()
	}
	next.log = &e.activity
	next.record()
	e.tunnels[plan.key] = next
	return next
}

func (at *activeTunnel) waitForRetry() bool {
	timer := time.NewTimer(time.Until(at.retryAt))
	defer timer.Stop()
	select {
	case <-at.ctx.Done():
		at.stop()
		return false
	case <-timer.C:
	case <-at.retryNow:
	}
	at.mu.Lock()
	defer at.mu.Unlock()
	if at.ctx.Err() != nil {
		at.status = StatusStopped
		return false
	}
	at.status, at.retryAt = StatusStarting, time.Time{}
	at.record()
	return true
}

func (e *Engine) recoverListener(at *activeTunnel, plan *recovery) {
	attempt := at.attempt
	if time.Since(at.startedAt) >= time.Minute {
		attempt = 0
	}
	first := attempt + 1
	for attempt < RetryLimit {
		attempt++
		next := e.schedule(at, plan, attempt)
		if next == nil {
			at.stop()
			return
		}
		at = next
		if attempt == first {
			plan.notify(at, StatusRetrying)
		}
		if !at.waitForRetry() {
			return
		}
		c, err := plan.reload()
		if err != nil {
			plan.fail(at, "Profile changed or unavailable. Reload and start manually.")
			return
		}
		ctx, cancel := context.WithTimeout(at.ctx, 30*time.Second)
		err = at.open(ctx, c, nil, &plan.route)
		cancel()
		switch {
		case err == nil:
			plan.notify(at, StatusActive)
			e.serve(plan.parent, at, plan)
			return
		case at.ctx.Err() != nil:
			at.stop()
			return
		case sshclient.RetryableDial(err):
			at.cancel()
		case errors.Is(err, sshclient.ErrRouteChanged), errors.Is(err, config.ErrProxyKeyring):
			plan.fail(at, "Proxy settings changed or unavailable. Review and start manually.")
			return
		default:
			plan.fail(at, "Recovery stopped. Check host trust, login and binding.")
			return
		}
	}
	plan.fail(at, "Recovery attempts exhausted. Start manually to try again.")
}
