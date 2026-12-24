package tunnel

import "time"

// SetInspection enables sampling only while the user is inspecting the
// selected tunnel. Disabling it also releases all buffered samples.
func (e *Engine) SetInspection(id string, enabled bool) {
	e.mu.RLock()
	at := e.tunnels[id]
	e.mu.RUnlock()
	if at == nil {
		return
	}
	at.packetMu.Lock()
	defer at.packetMu.Unlock()
	at.inspecting = enabled
	if !enabled {
		at.packets = nil
	}
}

// RecordPacket stores a sample of a live packet into the tunnel's circular buffer.
func (at *activeTunnel) RecordPacket(dir DataDirection, data []byte) {
	at.packetMu.Lock()
	defer at.packetMu.Unlock()
	if !at.inspecting {
		return
	}

	sampleLen := len(data)
	if sampleLen > 512 {
		sampleLen = 512
	}
	sample := make([]byte, sampleLen)
	copy(sample, data[:sampleLen])

	pkt := TrafficPacket{
		Timestamp: time.Now(),
		Direction: dir,
		Length:    len(data),
		Data:      sample,
	}

	if len(at.packets) >= 150 {
		at.packets = append(at.packets[1:], pkt)
	} else {
		at.packets = append(at.packets, pkt)
	}
}

// GetRecentPackets returns a copy of recently captured packets for inspection.
func (e *Engine) GetRecentPackets(tunnelID string) []TrafficPacket {
	e.mu.RLock()
	at, exists := e.tunnels[tunnelID]
	e.mu.RUnlock()

	if !exists {
		return nil
	}

	at.packetMu.RLock()
	defer at.packetMu.RUnlock()

	res := make([]TrafficPacket, len(at.packets))
	copy(res, at.packets)
	return res
}

// ClearPackets empties the packet history buffer for a tunnel.
func (e *Engine) ClearPackets(tunnelID string) {
	e.mu.RLock()
	at, exists := e.tunnels[tunnelID]
	e.mu.RUnlock()

	if !exists {
		return
	}

	at.packetMu.Lock()
	at.packets = nil
	at.packetMu.Unlock()
}
