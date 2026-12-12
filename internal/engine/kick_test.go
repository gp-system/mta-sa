package engine

import (
	"context"
	"errors"
	"testing"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type kickDriver struct {
	transport.Driver
	err  error
	sent []protocol.OutboundPacket
}

func (d *kickDriver) Send(_ transport.ClientID, _ uint16, p protocol.OutboundPacket) error {
	if d.err != nil {
		return d.err
	}
	d.sent = append(d.sent, p)
	return nil
}

func TestKickPlayer(t *testing.T) {
	d := &kickDriver{err: errors.New("send failed")}
	s, err := New(WithTransport(d))
	if err != nil {
		t.Fatal(err)
	}
	ctx := s.newContext(context.Background())
	s.players[4] = &Player{ID: 4, ElementID: 7, State: StateJoined}
	kick := func() error { return s.KickPlayer(ctx, 4, "Admin", "spam") }
	if !errors.Is(kick(), d.err) || s.players[4] == nil {
		t.Fatal("failed send should preserve player")
	}
	d.err = nil
	if err := kick(); err != nil {
		t.Fatal(err)
	}
	if s.players[4] != nil || kick() == nil || len(d.sent) != 1 {
		t.Fatal("expected exactly one kick")
	}
	p := d.sent[0]
	r := protocol.NewReader(p.Payload)
	code, err := r.CappedLE(5)
	if err != nil || code[0] != 19 || p.ID != protocol.PacketServerDisconnected {
		t.Fatalf("invalid disconnect: %+v", p)
	}
	if msg, err := r.String(161); err != nil || msg != "Admin (spam)" {
		t.Fatalf("message %q: %v", msg, err)
	}
}

func TestKickRemoval(t *testing.T) {
	ops := planStreamJob(streamJob{old: map[protocol.ElementID]streamEntity{7: {Kind: ElementPlayer}, 8: {Kind: ElementPlayer}}, kicked: 7})
	if len(ops) != 2 {
		t.Fatal(len(ops))
	}
	for _, op := range ops {
		r := protocol.NewReader(op.packet.Payload)
		id, err := r.ElementID()
		if err != nil || id != op.id || op.packet.ID != protocol.PacketPlayerQuit {
			t.Fatal(op)
		}
		code, err := r.CappedLE(3)
		if err != nil || code[0] != byte(8-id) {
			t.Fatal(id, code, err)
		}
	}
}
