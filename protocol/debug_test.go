package protocol

import (
	"bytes"
	"testing"
)

func TestScriptDebugPackets(t *testing.T) {
	for level := byte(0); level <= 3; level++ {
		visible := byte(1)
		if level == 0 {
			visible = 0
		}
		for _, tc := range []struct {
			packet OutboundPacket
			want   []byte
		}{
			{EncodeSetPlayerScriptDebugLevel(level), []byte{212, level}},
			{EncodeToggleDebugger(level != 0), []byte{138, visible}},
			{EncodeToggleDevTools(level != 0), []byte{224, visible}},
		} {
			if tc.packet.ID != PacketLua || tc.packet.Reliability != ReliableOrdered || !bytes.Equal(tc.packet.Payload, tc.want) {
				t.Fatalf("unexpected packet %+v, want Lua RPC %v", tc.packet, tc.want)
			}
		}
	}
}

func TestDebugEvent(t *testing.T) {
	p := EncodeDebugEvent(DebugEvent{Sequence: 1, Timestamp: 2, Severity: 4, Line: 3, RGB: [3]byte{4, 5, 6}, Category: "a", Context: "b", Resource: "c", File: "d", Message: "é", CorrelationID: "f"})
	want := []byte{2, 1, 0, 0, 0, 2, 0, 0, 0, 1, 4, 3, 0, 0, 0, 1, 0, 0, 0, 4, 5, 6, 1, 0, 'a', 1, 0, 'b', 1, 0, 'c', 1, 0, 'd', 2, 0, 195, 169, 1, 0, 'f'}
	if p.ID != 110 || p.Priority != PriorityHigh || p.Reliability != ReliableOrdered || !bytes.Equal(p.Payload, want) {
		t.Fatalf("%+v", p)
	}
	for _, n := range []int{2047, 2048} {
		msg := bytes.Repeat([]byte{'a'}, n)
		p := EncodeDebugEvent(DebugEvent{Message: string(msg) + "é"})
		if len(p.Payload) != 34+n || !bytes.Equal(p.Payload[32:32+n], msg) {
			t.Fatal(len(p.Payload))
		}
	}
}
