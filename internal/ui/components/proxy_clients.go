package components

import (
	"cmp"
	"slices"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
)

type proxyRow struct {
	tunnel.ProxyClient
	sentRate, receivedRate int64
}

var proxyOrders = [...]string{"ID", "Rate", "Bytes", "Newest", "State"}

// ProxyTable displays the live clients of one listener. Only the current
// sample survives a refresh. Rate comparisons use IDs, never row positions.
type ProxyTable struct {
	Limit        int
	rows         []proxyRow
	at           time.Time
	index, order int
}

// Sample computes bidirectional bytes per second over the actual polling interval.
func (v *ProxyTable) Sample(now time.Time, clients []tunnel.ProxyClient) {
	selected := v.Selected()
	last := make(map[uint64]proxyRow, len(v.rows))
	for _, row := range v.rows {
		last[row.ID] = row
	}
	rows := make([]proxyRow, len(clients))
	for i, c := range clients {
		row := proxyRow{ProxyClient: c}
		prev, ok := last[c.ID]
		if elapsed := now.Sub(v.at).Seconds(); ok && elapsed > 0 {
			row.sentRate = max(0, int64(float64(c.Sent-prev.Sent)/elapsed))
			row.receivedRate = max(0, int64(float64(c.Received-prev.Received)/elapsed))
		}
		rows[i] = row
	}
	v.rows, v.at = rows, now
	v.sort(selected)
}

// Selected returns the stable ID of the highlighted client, or zero when empty.
func (v *ProxyTable) Selected() uint64 {
	if len(v.rows) == 0 {
		return 0
	}
	return v.rows[v.index].ID
}

// Move changes the highlighted row, clamping at the list boundaries.
func (v *ProxyTable) Move(delta int) {
	v.index = max(0, min(v.index+delta, len(v.rows)-1))
}

// CycleSort selects the next ordering while retaining the highlighted client.
func (v *ProxyTable) CycleSort() {
	v.order = (v.order + 1) % len(proxyOrders)
	v.sort(v.Selected())
}

func (v *ProxyTable) sort(selected uint64) {
	slices.SortFunc(v.rows, func(a, b proxyRow) int {
		var n int
		switch v.order {
		case 1:
			n = cmp.Compare(b.sentRate+b.receivedRate, a.sentRate+a.receivedRate)
		case 2:
			n = cmp.Compare(b.Sent+b.Received, a.Sent+a.Received)
		case 3:
			n = b.StartedAt.Compare(a.StartedAt)
		case 4:
			n = cmp.Compare(a.State, b.State)
		}
		return cmp.Or(n, cmp.Compare(a.ID, b.ID))
	})
	for i, row := range v.rows {
		if row.ID == selected {
			v.index = i
			return
		}
	}
	v.Move(0)
}

// HideDestinations immediately discards previously revealed names.
func (v *ProxyTable) HideDestinations() {
	for i := range v.rows {
		v.rows[i].Destination = ""
	}
}

// RevealDestinations updates visible names without resetting rate measurements.
func (v *ProxyTable) RevealDestinations(clients []tunnel.ProxyClient) {
	names := make(map[uint64]string, len(clients))
	for _, c := range clients {
		names[c.ID] = c.Destination
	}
	for i := range v.rows {
		v.rows[i].Destination = names[v.rows[i].ID]
	}
}
