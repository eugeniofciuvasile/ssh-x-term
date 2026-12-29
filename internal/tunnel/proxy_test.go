package tunnel

import (
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"testing"
	"time"
)

func waitClients(t *testing.T, p *Proxy, count int) []ProxyClient {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for {
		s, ok := p.Snapshot(false)
		if !ok {
			t.Fatal("listener stopped")
		}
		if len(s.Clients) == count {
			return s.Clients
		}
		if time.Now().After(until) {
			t.Fatalf("got %d clients, want %d", len(s.Clients), count)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestLiveProxyControls(t *testing.T) {
	host, _, waiting := dynamicGateway(t)
	e, key, at := startDynamic(t, host)
	p := e.Proxy(key)
	if p == nil {
		t.Fatal("missing proxy")
	}
	address := at.listener.Addr().String()
	request := func(c net.Conn, port byte) {
		t.Helper()
		frame := append([]byte{5, 1, 0, 3, 12}, []byte("echo.invalid")...)
		if _, err := c.Write(append(frame, 0, port)); err != nil {
			t.Fatal(err)
		}
		if port == 80 {
			readReply(t, c, []byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		}
	}
	ping := func(c net.Conn) {
		t.Helper()
		if _, err := io.WriteString(c, "test"); err != nil {
			t.Fatal(err)
		}
		readReply(t, c, []byte("test"))
	}
	first := dynamicClient(t, address)
	request(first, 80)
	ping(first)
	row := waitClients(t, p, 1)[0]
	if row.Destination != "" || row.State != "Active" || row.Sent != 4 || row.Received != 4 {
		t.Fatal("expected masked active stream with application bytes only")
	}
	if s, _ := p.Snapshot(true); s.Clients[0].Destination != "echo.invalid:80" {
		t.Fatal("missing explicit destination")
	}
	if len(e.GetRecentPackets(key)) != 0 {
		t.Fatal("monitor enabled payload inspection")
	}

	second := dynamicClient(t, address)
	if !p.SetPaused(true) || !e.GetRuntimeInfo(key).Paused {
		t.Fatal("pause failed")
	}
	request(second, 80)
	ping(second)
	third, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		t.Fatal("paused listener released its socket", err)
	}
	defer third.Close()
	third.SetDeadline(time.Now().Add(time.Second))
	third.Write([]byte{5, 1, 0})
	n, err := third.Read(make([]byte, 2))
	if n != 0 || err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("paused listener did not reject a new client")
	}
	ping(first)
	if !p.Disconnect(row.ID) || p.Disconnect(row.ID) {
		t.Fatal("disconnect reused an ID")
	}
	if _, err := first.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("disconnected socket remained open")
	}
	survivor := waitClients(t, p, 1)[0]
	if survivor.ID == row.ID {
		t.Fatal("closed the wrong client")
	}
	ping(second)
	if !p.SetPaused(false) {
		t.Fatal("resume failed")
	}

	pending := dynamicClient(t, address)
	request(pending, 81)
	select {
	case <-waiting:
	case <-time.After(2 * time.Second):
		t.Fatal("gateway did not receive request")
	}
	for _, c := range waitClients(t, p, 2) {
		if c.ID != survivor.ID && (c.State != "Opening" || !p.Disconnect(c.ID)) {
			t.Fatal("could not cancel pending channel")
		}
	}
	waitClients(t, p, 1)
	ping(second)
	if !e.StopProxy(p) || p.SetPaused(true) || e.Proxy(key) != nil {
		t.Fatal("listener did not stop")
	}

	// Simulate a quick restart on the same saved route before confirmation.
	next, err := e.reserve(t.Context(), key, at.bind, at.config, LoopbackOnly)
	if err != nil || next == nil {
		t.Fatal(err)
	}
	replacement := next.proxy.admit()
	defer next.proxy.remove(replacement)
	if replacement.id != row.ID || p.Disconnect(row.ID) || e.StopProxy(p) ||
		replacement.ctx.Err() != nil {
		t.Fatal("stale handle affected a replacement listener")
	}
}

func TestConcurrentProxySnapshots(t *testing.T) {
	p := newProxy(t.Context(), "test", "127.0.0.1:1080")
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			for range 100 {
				if c := p.admit(); c != nil {
					c.sent.Add(1)
					p.remove(c)
				}
			}
		})
	}
	for i := range 100 {
		p.SetPaused(i%2 == 0)
		s, _ := p.Snapshot(false)
		for _, c := range s.Clients {
			p.Disconnect(c.ID)
		}
	}
	workers.Wait()
	waitClients(t, p, 0)
}
