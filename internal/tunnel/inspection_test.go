package tunnel

import "testing"

func TestInspectionRequiresOptInAndClears(t *testing.T) {
	at := &activeTunnel{}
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
