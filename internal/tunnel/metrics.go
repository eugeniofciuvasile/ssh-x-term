package tunnel

import (
	"math"
	"slices"
	"sync/atomic"
	"time"
)

// RateSample holds application bytes per second for one listener interval.
// Forward follows the accepted socket toward the service, including on -R.
type RateSample struct {
	At             time.Time
	Forward, Reply int64
}

// All fields are protected by activeTunnel.mu. No client or destination data
// is needed to calculate rates.
type routeMetrics struct {
	latest  RateSample
	totals  [2]int64
	history []RateSample
	gateway gatewayTiming
}

// ConfigureMetrics applies saved preferences to running and future listeners.
// A shorter window takes effect immediately, even when a graph is closed.
func (e *Engine) ConfigureMetrics(retention time.Duration, timing bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.retention = min(30*time.Minute, max(0, retention))
	e.timing = timing
	now := time.Now()
	for _, at := range e.tunnels {
		at.mu.Lock()
		at.metrics.expire(now, e.retention)
		if !timing {
			at.metrics.gateway.clear()
		}
		at.mu.Unlock()
	}
}

func (m *routeMetrics) expire(now time.Time, retention time.Duration) {
	m.gateway.expire(now, retention)
	if retention == 0 {
		m.history = nil
		return
	}
	for len(m.history) > 0 && now.Sub(m.history[0].At) >= retention {
		m.history[0] = RateSample{}
		m.history = m.history[1:]
	}
}

func (m *routeMetrics) sample(now time.Time, start time.Time, totals [2]int64, keep time.Duration) {
	previous := m.latest.At
	if previous.IsZero() {
		previous = start
	}
	elapsed := now.Sub(previous).Seconds()
	if elapsed <= 0 {
		return
	}
	rate := func(i int) int64 {
		return max(0, int64(math.Round(float64(totals[i]-m.totals[i])/elapsed)))
	}
	m.latest = RateSample{At: now, Forward: rate(0), Reply: rate(1)}
	m.totals = totals
	m.expire(now, keep)
	if keep > 0 {
		m.history = append(m.history, m.latest)
	}
}

// Sample on the listener lifetime, independently of terminal frame rates.
func (e *Engine) trackTraffic(at *activeTunnel) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-at.ctx.Done():
			return
		case <-ticker.C:
			e.mu.RLock()
			at.mu.Lock()
			if at.ctx.Err() == nil {
				totals := [2]int64{
					atomic.LoadInt64(&at.bytesIn), atomic.LoadInt64(&at.bytesOut),
				}
				at.metrics.sample(time.Now(), at.startedAt, totals, e.retention)
			}
			at.mu.Unlock()
			e.mu.RUnlock()
		}
	}
}

// RouteHistory snapshots one active listener generation, oldest sample first.
// A stale selection never receives a replacement listener's data.
func (e *Engine) RouteHistory(key string, start time.Time) []RateSample {
	e.mu.RLock()
	defer e.mu.RUnlock()
	at := e.tunnels[key]
	if at == nil || e.retention == 0 {
		return nil
	}
	at.mu.Lock()
	defer at.mu.Unlock()
	if at.status != StatusActive || at.ctx.Err() != nil || at.startedAt != start {
		return nil
	}
	at.metrics.expire(time.Now(), e.retention)
	return slices.Clone(at.metrics.history)
}
