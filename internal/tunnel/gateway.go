package tunnel

import "time"

const (
	probeInterval = 10 * time.Second
	probeDeadline = 5 * time.Second
)

type gatewayTiming struct {
	sent, received time.Time
	busy           bool
	rtt            time.Duration
}

func (g *gatewayTiming) clear() {
	// Keep the outstanding request slot until its goroutine finishes.
	g.sent, g.received = time.Time{}, time.Time{}
	g.rtt = 0
}

func (g *gatewayTiming) begin(now time.Time) bool {
	if g.busy || now.Sub(g.sent) < probeInterval {
		return false
	}
	g.busy = true
	g.sent = now
	return true
}

func (g *gatewayTiming) finish(now time.Time, err error) {
	g.busy = false
	if err == nil && !g.sent.IsZero() && now.Sub(g.sent) <= probeDeadline {
		g.received, g.rtt = now, now.Sub(g.sent)
	}
}

func (g gatewayTiming) latency(now time.Time) time.Duration {
	if g.received.IsZero() || now.Sub(g.received) >= probeInterval+probeDeadline {
		return 0
	}
	return g.rtt
}

// MeasureGateway requests an asynchronous timing sample on the selected
// listener. SSH global requests lack independent cancellation, so never queue
// another probe behind a slow peer or set a deadline on the shared transport.
func (e *Engine) MeasureGateway(key string) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	at := e.tunnels[key]
	if !e.timing || at == nil {
		return
	}
	at.mu.Lock()
	defer at.mu.Unlock()
	if at.status != StatusActive || at.ctx.Err() != nil || !at.metrics.gateway.begin(time.Now()) {
		return
	}
	client := at.sshClient.SSHClient()
	go func() {
		// Either SSH success or failure acknowledges the request.
		_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
		now := time.Now()
		at.mu.Lock()
		defer at.mu.Unlock()
		if at.ctx.Err() == nil {
			at.metrics.gateway.finish(now, err)
		}
	}()
}
