package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type debugTransport struct {
	transport.Driver
	sent map[transport.ClientID][]protocol.OutboundPacket
	fail int
}

func (d *debugTransport) Send(id transport.ClientID, _ uint16, p protocol.OutboundPacket) error {
	d.sent[id] = append(d.sent[id], p)
	if len(d.sent[id]) == d.fail {
		return errors.New("send failed")
	}
	return nil
}

func debugEngine(t *testing.T) (*Engine, *debugTransport) {
	t.Helper()
	d := &debugTransport{sent: make(map[transport.ClientID][]protocol.OutboundPacket)}
	s, err := New(WithTransport(d))
	if err != nil {
		t.Fatal(err)
	}
	for i := transport.ClientID(1); i <= 5; i++ {
		s.players[i] = &Player{ID: i, State: StateJoined}
	}
	return s, d
}

func TestDebugModes(t *testing.T) {
	s, d := debugEngine(t)
	for mode := 0; mode <= 4; mode++ {
		id := transport.ClientID(mode + 1)
		if err := s.SetPlayerDebugMode(id, mode); err != nil {
			t.Fatal(err)
		}
		level := min(mode, 3)
		if got, ok := s.GetPlayerScriptDebugLevel(id); !ok || got != level {
			t.Fatal(got)
		}
		visible, dev := byte(0), byte(0)
		if mode == 4 {
			dev = 1
		} else if mode > 0 {
			visible = 1
		}
		packets := d.sent[id]
		if len(packets) != 3 {
			t.Fatal(packets)
		}
		for i, want := range [][]byte{{212, byte(level)}, {138, visible}, {224, dev}} {
			if packets[i].ID != protocol.PacketLua || !bytes.Equal(packets[i].Payload, want) {
				t.Fatal(packets[i])
			}
		}
	}
	for level, minimum := range []int{3, 1, 2, 3, 3} {
		clear(d.sent)
		if err := s.OutputDebugString("test", DebugOptions{Level: level, RGB: &[3]byte{7, 8, 9}}); err != nil {
			t.Fatal(err)
		}
		for mode := 0; mode <= 4; mode++ {
			packets := d.sent[transport.ClientID(mode+1)]
			if mode < minimum {
				if len(packets) != 0 {
					t.Fatal(mode, level)
				}
				continue
			}
			if len(packets) != 1 || packets[0].ID != protocol.PacketDebugEvent || packets[0].Payload[10] != byte(level) {
				t.Fatal(mode, level, packets)
			}
			if (level == 0 || level == 4) && !bytes.Equal(packets[0].Payload[19:22], []byte{7, 8, 9}) {
				t.Fatal(packets)
			}
		}
	}
}

func TestDebugErrors(t *testing.T) {
	s, d := debugEngine(t)
	s.players[2] = &Player{ID: 2, ScriptDebugLevel: 3}
	for _, err := range []error{s.SetPlayerScriptDebugLevel(0, 1), s.SetPlayerScriptDebugLevel(2, 1), s.SetPlayerScriptDebugLevel(1, 4), s.SetPlayerDebugMode(1, -1), s.OutputDebugString("bad", DebugOptions{Level: 5})} {
		if err == nil {
			t.Fatal("accepted invalid request")
		}
	}
	if len(d.sent) != 0 {
		t.Fatal(d.sent)
	}
	for i := 1; i <= 3; i++ {
		clear(d.sent)
		d.fail = i
		if s.SetPlayerDebugMode(1, 4) == nil || s.players[1].ScriptDebugLevel != 0 {
			t.Fatal(i)
		}
	}
	clear(d.sent)
	d.fail = 0
	for _, level := range []int{3, 0} {
		if err := s.SetPlayerScriptDebugLevel(1, level); err != nil {
			t.Fatal(err)
		}
	}
	if len(d.sent[1]) != 4 || !bytes.Equal(d.sent[1][3].Payload, []byte{138, 0}) {
		t.Fatal(d.sent)
	}
	clear(d.sent)
	if err := s.OutputDebugString("hidden", DebugOptions{}); err != nil || len(d.sent) != 0 {
		t.Fatal(err, d.sent)
	}
}

func TestDebugDuplicates(t *testing.T) {
	s, d := debugEngine(t)
	s.players[1].ScriptDebugLevel = 3
	for _, m := range []string{"a", "b", "a", "b", "a", "b", "a"} {
		if err := s.OutputDebugString(m, DebugOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	s.flushDebug(s.debug.lastOutput.Add(5 * time.Second))
	if len(d.sent[1]) != 2 {
		t.Fatal(d.sent)
	}
	s.flushDebug(s.debug.lastOutput.Add(6 * time.Second))
	packets := d.sent[1]
	if len(packets) != 5 || packets[2].Payload[15] != 2 || packets[3].Payload[15] != 2 || packets[4].Payload[15] != 1 {
		t.Fatal(packets)
	}
}

func TestDebugRemote(t *testing.T) {
	s, d := debugEngine(t)
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	client, host := newLink(a), newLink(b)
	ctx := s.newContext(t.Context())
	go host.serve(func(name string, data []json.RawMessage) ([]any, error) {
		return invoke(s, reflect.TypeFor[gameplayBackend](), ctx, name, data)
	})
	go client.serve(nil)
	r := &remoteBackend{link: client}
	if err := r.SetPlayerDebugMode(1, 4); err != nil {
		t.Fatal(err)
	}
	if level, ok := r.GetPlayerScriptDebugLevel(1); !ok || level != 3 {
		t.Fatal(level, ok)
	}
	if err := r.OutputDebugString("remote", DebugOptions{Level: 4, RGB: &[3]byte{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	if len(d.sent[1]) != 4 || !bytes.Contains(d.sent[1][3].Payload, []byte("remote")) {
		t.Fatal(d.sent)
	}
}

func TestDebugReconnect(t *testing.T) {
	s, d := debugEngine(t)
	for id := range s.players {
		if id != 1 {
			delete(s.players, id)
		}
	}
	s.players[1].ScriptDebugLevel = 3
	if err := s.disconnectPlayer(s.newContext(t.Context()), 1, s.players[1], protocol.PacketPlayerQuit, nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.GetPlayerScriptDebugLevel(1); ok {
		t.Fatal("disconnected player retained")
	}
	s.players[1] = &Player{ID: 1, ConnectionID: 2, State: StateJoined}
	clear(d.sent)
	if err := s.OutputDebugString("new connection", DebugOptions{Level: 1}); err != nil || len(d.sent) != 0 {
		t.Fatal(err, d.sent)
	}
}
