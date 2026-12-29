package tunnel

import "time"

const (
	probeInterval = 10 * time.Second
	probeDeadline = 5 * time.Second
)

type latencyPoint struct {
	at  time.Time
	rtt time.Duration
}

type gatewayTiming struct {
	samples        []latencyPoint
	sent, received time.Time
	busy           bool
	rtt            time.Duration
}

func (g *gatewayTiming) clear() {
	// Keep the outstanding request slot until its goroutine finishes.
	g.sent, g.received = time.Time{}, time.Time{}
	g.rtt = 0
	g.samples = nil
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
		g.samples = append(g.samples, latencyPoint{now, g.rtt})
	}
}

// A fast acknowledgment can share a clock tick with its request.
func (g gatewayTiming) latency(now time.Time) (time.Duration, bool) {
	if g.received.IsZero() || now.Sub(g.received) >= probeInterval+probeDeadline {
		return 0, false
	}
	return g.rtt, true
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
		e.mu.RLock()
		defer e.mu.RUnlock()
		at.mu.Lock()
		defer at.mu.Unlock()
		if at.ctx.Err() == nil {
			at.metrics.gateway.finish(now, err)
			at.metrics.gateway.expire(now, e.retention)
		}
	}()
}

func (g *gatewayTiming) expire(now time.Time, keep time.Duration) {
	for len(g.samples) > 0 && now.Sub(g.samples[0].at) >= keep {
		g.samples[0] = latencyPoint{}
		g.samples = g.samples[1:]
	}
}

// GatewayHistory returns actual SSH round trips for one listener within
// the same retention window as its traffic charts. It never schedules a probe.
func (e *Engine) GatewayHistory(key string, start time.Time) []time.Duration {
	e.mu.RLock()
	defer e.mu.RUnlock()
	at := e.tunnels[key]
	if at == nil || !e.timing || e.retention == 0 {
		return nil
	}
	at.mu.RLock()
	defer at.mu.RUnlock()
	if at.status != StatusActive || at.startedAt != start {
		return nil
	}
	var points []time.Duration
	now := time.Now()
	for _, sample := range at.metrics.gateway.samples {
		if now.Sub(sample.at) < e.retention {
			points = append(points, sample.rtt)
		}
	}
	return points
}
