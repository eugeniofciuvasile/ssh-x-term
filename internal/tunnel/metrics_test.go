package tunnel

import (
	"errors"
	"io"
	"os"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestRouteMeasurements(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := &Engine{tunnels: make(map[string]*activeTunnel)}
		defer e.StopAll()
		e.ConfigureMetrics(3*time.Second, false)
		start := time.Now()
		at := newInstance(t.Context(), "a", Binding{}, config.TunnelConfig{})
		at.startedAt, at.status = start, StatusActive
		e.tunnels["a"] = at
		go e.trackTraffic(at)
		synctest.Wait()
		for i := int64(1); i <= 5; i++ {
			atomic.AddInt64(&at.bytesIn, i)
			atomic.AddInt64(&at.bytesOut, i*10)
			time.Sleep(time.Second)
			synctest.Wait()
		}
		history := e.RouteHistory("a", start)
		if len(history) != 3 || history[0].Forward != 3 || history[2].Reply != 50 {
			t.Fatal("wrong rates or expiry", history)
		}
		history[0].Forward = 300
		if e.RouteHistory("a", start)[0].Forward != 3 || e.RouteHistory("a", time.Now()) != nil {
			t.Fatal("mutable snapshot or generation mismatch")
		}
		e.ConfigureMetrics(time.Second, false)
		if len(e.RouteHistory("a", start)) != 1 {
			t.Fatal("shorter window did not expire old samples immediately")
		}
		e.ConfigureMetrics(0, false)
		time.Sleep(time.Second)
		synctest.Wait()
		if e.RouteHistory("a", start) != nil || at.metrics.history != nil ||
			e.GetRuntimeInfo("a").Rate.Forward != 0 {
			t.Fatal("turning off retention must preserve live rates only")
		}
		e.ConfigureMetrics(time.Hour, true)
		time.Sleep(time.Second)
		synctest.Wait()
		if len(e.RouteHistory("a", start)) != 1 || e.retention != 30*time.Minute {
			t.Fatal("expired samples reappeared or retention exceeded its bound")
		}
		e.StopAll()
		synctest.Wait()
		if at.metrics.history != nil || e.RouteHistory("a", start) != nil {
			t.Fatal("retained metrics after stop")
		}
	})
}

func TestRateElapsedTime(t *testing.T) {
	now := time.Now()
	var m routeMetrics
	m.sample(now.Add(2*time.Second), now, [2]int64{1000, 40}, time.Minute)
	m.sample(now.Add(6*time.Second), now, [2]int64{1400, 20}, time.Minute)
	if m.history[0].Forward != 500 || m.latest.Forward != 100 || m.latest.Reply != 0 {
		t.Fatal("elapsed time or counter reset", m.history)
	}
}

func TestGatewayTiming(t *testing.T) {
	now := time.Now()
	var g gatewayTiming
	if !g.begin(now) || g.begin(now.Add(time.Hour)) {
		t.Fatal("overlapping probes")
	}
	g.finish(now.Add(27*time.Millisecond), nil)
	rtt, ok := g.latency(now.Add(time.Second))
	if !ok || rtt != 27*time.Millisecond || g.begin(now.Add(time.Second)) {
		t.Fatal("wrong RTT or missing throttle")
	}
	if _, ok := g.latency(now.Add(20 * time.Second)); ok || !g.begin(now.Add(probeInterval)) {
		t.Fatal("stale timing")
	}
	now = now.Add(time.Minute)
	g.finish(now, nil)
	if _, ok := g.latency(now); ok || !g.begin(now) {
		t.Fatal("accepted late reply")
	}
	g.clear()
	if g.begin(now) {
		t.Fatal("clearing a sample released an outstanding request")
	}
	g.finish(now.Add(time.Second), nil)
	if _, ok := g.latency(now); ok || !g.begin(now) {
		t.Fatal("restored a disabled sample")
	}
	g.finish(now.Add(time.Second), errors.New("closed"))
	if _, ok := g.latency(now); ok {
		t.Fatal("timed failed request")
	}
}

func TestGatewayReplyWithinClockTick(t *testing.T) {
	now := time.Now()
	var g gatewayTiming
	if !g.begin(now) {
		t.Fatal("probe did not start")
	}
	g.finish(now, nil)
	if rtt, ok := g.latency(now); !ok || rtt != 0 {
		t.Fatal("lost reply within a single clock tick")
	}
	if _, ok := g.latency(now.Add(probeInterval + probeDeadline)); ok {
		t.Fatal("expired reading still visible")
	}
}

// A negative SSH keepalive acknowledgment is still a round trip. Exercise
// this against both the Go test server and the disposable OpenSSH guest.
func checkGatewayMetrics(t *testing.T, e *Engine, key string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		e.MeasureGateway(key)
		rt := e.GetRuntimeInfo(key)
		if rt.HasGatewayRTT && !rt.Rate.At.IsZero() {
			if len(e.RouteHistory(key, rt.StartedAt)) == 0 || len(e.GetRecentPackets(key)) > 0 {
				t.Fatal("missing history or unexpected packet capture")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("missing gateway timing or rate sample", rt.Status, rt.GatewayRTT)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestMetricsAcrossRecovery(t *testing.T) {
	e, host, rule, accepted := recoveryFixture(t)
	key := host.TunnelKey(rule.ID)
	e.ConfigureMetrics(time.Minute, true)
	address := ListenerFor(host.Host, rule).Address()
	client := dynamicClient(t, address)
	req := append([]byte{5, 1, 0, 3, 12}, []byte("echo.invalid")...)
	client.Write(append(req, 0, 80, 'o', 'k'))
	readReply(t, client, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0, 'o', 'k'})
	checkGatewayMetrics(t, e, key)
	rt := e.GetRuntimeInfo(key)
	if rt.BytesIn != 2 || rt.BytesOut != 2 || rt.Rate.Forward == 0 || rt.Rate.Reply == 0 {
		t.Fatal("missing traffic or SSH control bytes counted", rt.Rate)
	}
	e.ConfigureMetrics(0, false)
	e.MeasureGateway(key)
	if e.GetRuntimeInfo(key).HasGatewayRTT || e.RouteHistory(key, rt.StartedAt) != nil {
		t.Fatal("disabled measurement retained data")
	}
	if _, err := client.Write([]byte("still here")); err != nil {
		t.Fatal(err)
	}
	readReply(t, client, []byte("still here"))
	if e.SetInspection(key, true) != rt.StartedAt {
		t.Fatal("inspection did not bind to the active generation")
	}
	e.mu.RLock()
	old := e.tunnels[key]
	e.mu.RUnlock()
	old.RecordPacket(DirLocalToRemote, []byte("fixture"))
	(<-accepted).Close()
	waitStatus(t, e, key, StatusRetrying)
	if !e.SetInspection(key, true).IsZero() || len(old.packets) != 0 || old.inspecting {
		t.Fatal("inspection survived a disconnect")
	}
	e.RetryNow(key)
	next := waitStatus(t, e, key, StatusActive)
	if next.StartedAt == rt.StartedAt || next.HasGatewayRTT || next.BytesIn != 0 {
		t.Fatal("carried metrics across recovery")
	}
	client.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := io.Copy(io.Discard, client); errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("old client survived recovery")
	}
}
