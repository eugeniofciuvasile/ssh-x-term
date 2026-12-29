package tunnel

import (
	"testing"
	"time"
)

func TestNetworkActivity(t *testing.T) {
	e, host, rule, accepted := recoveryFixture(t)
	key := host.TunnelKey(rule.ID)
	e.ConfigureMetrics(time.Minute, true)
	checkGatewayMetrics(t, e, key)
	first := e.GetRuntimeInfo(key)
	if len(e.GatewayHistory(key, first.StartedAt)) != 1 {
		t.Fatal("missing RTT")
	}
	p := e.Proxy(key)
	p.SetPaused(true)
	if e.StopForRestart(key, first.StartedAt) {
		t.Fatal("resumed paused proxy")
	}
	p.SetPaused(false)
	(<-accepted).Close()
	waitStatus(t, e, key, StatusRetrying)
	e.RetryNow(key)
	second := waitStatus(t, e, key, StatusActive)
	if len(e.GatewayHistory(key, first.StartedAt)) != 0 || e.StopForRestart(key, first.StartedAt) {
		t.Fatal("stale handle affected a restored proxy")
	}
	if !e.StopForRestart(key, second.StartedAt) {
		t.Fatal("failed to retire selected listener")
	}
	events := e.Activity()
	want := []Status{
		StatusStarting, StatusActive, StatusRetrying, StatusStarting, StatusActive, StatusStopped,
	}
	if len(events) != len(want) {
		t.Fatal(events)
	}
	for i, ev := range events {
		if ev.Key != key || ev.Status != want[i] || ev.At.IsZero() {
			t.Fatal("wrong transition", ev)
		}
	}
	at := &activeTunnel{log: &e.activity, key: "synthetic", status: StatusStopped}
	for range 80 {
		at.record()
	}
	if got := e.Activity(); len(got) != 64 || got[0].Key != "synthetic" {
		t.Fatal("unbounded activity")
	}
}
