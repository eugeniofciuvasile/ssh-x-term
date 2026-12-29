package tunnel

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestInspectionRequiresOptInAndClears(t *testing.T) {
	at := &activeTunnel{ctx: t.Context(), status: StatusActive, startedAt: time.Now()}
	e := &Engine{tunnels: map[string]*activeTunnel{"one": at}}
	at.RecordPacket(DirLocalToRemote, []byte("before"))
	if len(e.GetRecentPackets("one")) != 0 {
		t.Fatal("unexpected capture")
	}
	e.SetInspection("one", true)
	at.RecordPacket(DirLocalToRemote, []byte("fixture"))
	if len(e.GetRecentPackets("one")) != 1 {
		t.Fatal("missing sample")
	}
	e.SetInspection("one", false)
	at.RecordPacket(DirLocalToRemote, []byte("after"))
	if len(e.GetRecentPackets("one")) != 0 {
		t.Fatal("retained capture")
	}
}

func TestForwardingSampleDirections(t *testing.T) {
	for _, kind := range []config.TunnelType{config.TunnelTypeRemote, config.TunnelTypeLocal} {
		t.Run(string(kind), func(t *testing.T) {
			at := &activeTunnel{config: config.TunnelConfig{Type: kind}, inspecting: true}
			client, listener := net.Pipe()
			service, target := net.Pipe()
			defer client.Close()
			defer service.Close()
			deadline := time.Now().Add(2 * time.Second)
			for _, c := range []net.Conn{client, listener, service, target} {
				c.SetDeadline(deadline)
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer listener.Close()
				defer target.Close()
				new(Engine).pipeBidirectional(listener, target, at, nil)
			}()
			send := func(src, dst net.Conn, text string) {
				t.Helper()
				if _, err := io.WriteString(src, text); err != nil {
					t.Fatal(err)
				}
				buf := make([]byte, len(text))
				if _, err := io.ReadFull(dst, buf); err != nil || string(buf) != text {
					t.Fatal(err)
				}
			}
			send(client, service, "request")
			send(service, client, "reply")
			client.Close()
			service.Close()
			<-done
			request, reply := DirLocalToRemote, DirRemoteToLocal
			if kind == config.TunnelTypeRemote {
				request, reply = reply, request
			}
			if len(at.packets) != 2 || at.packets[0].Direction != request ||
				at.packets[1].Direction != reply || at.bytesIn != 7 || at.bytesOut != 5 {
				t.Fatal("wrong traffic counters or labels", at.packets)
			}
		})
	}
}
