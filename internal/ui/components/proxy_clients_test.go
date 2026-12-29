package components

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
)

func TestProxyClientTable(t *testing.T) {
	var v ProxyTable
	now := time.Unix(1000, 0)
	clients := []tunnel.ProxyClient{
		{ID: 8, State: "Opening", StartedAt: now},
		{ID: 3, State: "Active", StartedAt: now.Add(-time.Minute), Received: 500},
	}
	v.Sample(now, clients)
	if v.Selected() != 3 {
		t.Fatal("default order unstable")
	}
	v.CycleSort()
	clients[0].Sent = 2048
	clients[1].Received += 400
	v.Sample(now.Add(2*time.Second), clients)
	if v.Selected() != 3 || v.index != 1 ||
		v.rows[0].sentRate != 1024 || v.rows[1].receivedRate != 200 {
		t.Fatal("incorrect rates or changed selection", v)
	}
	for range len(proxyOrders) {
		v.CycleSort()
		if v.Selected() != 3 {
			t.Fatal("sort moved selection")
		}
	}
	clients[0].Destination = "private.invalid:80"
	v.RevealDestinations(clients)
	if !strings.Contains(v.View(115, 24, "lab", true, true), "private.invalid:80") {
		t.Fatal("reveal missing")
	}
	v.HideDestinations()
	for _, size := range [][2]int{{10, 4}, {35, 9}, {60, 15}, {80, 22}, {116, 35}} {
		w, h := size[0], size[1]
		view := v.View(w, h, "127.0.0.1:1080 · 端末", true, false)
		if strings.Contains(view, "private") || lipgloss.Height(view) != h ||
			lipgloss.Width(view) != w {
			t.Fatalf("incorrect size or leaked destination at %dx%d", w, h)
		}
		if w >= 60 && !strings.Contains(view, "Paused") {
			t.Fatal("hidden pause state")
		}
	}
	v.Point(80, 22, v.layout(80, 22).top)
	if v.Selected() != 8 {
		t.Fatal("incorrect mouse target")
	}
	v.Sample(now.Add(3*time.Second), clients[1:])
	if v.Selected() != 3 || len(v.rows) != 1 {
		t.Fatal("expired client retained")
	}
	v.Sample(now.Add(4*time.Second), nil)
	if v.Selected() != 0 || !strings.Contains(v.View(80, 22, "test", false, false), "Waiting") {
		t.Fatal("empty state missing")
	}
}
