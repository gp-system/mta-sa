package engine

import (
	"context"
	"reflect"
	"testing"

	"github.com/gp-system/mta-sa/protocol"
)

func TestVehicleStartExit(t *testing.T) {
	d := &kickDriver{}
	s, err := New(WithTransport(d))
	if err != nil {
		t.Fatal(err)
	}
	ctx := s.newContext(context.Background())
	p := &Player{ID: 4, ElementID: 7, State: StateJoined, Spawned: true, OccupiedVehicle: 8, OccupiedSeat: 1}
	s.players[p.ID] = p
	s.vehicles[8] = Vehicle{ID: 8, Model: 411}
	s.known[p.ID] = map[protocol.ElementID]streamEntity{8: {}}
	send := func(action byte, vehicle protocol.ElementID) {
		t.Helper()
		w := &protocol.Writer{}
		if err := w.ElementID(7); err != nil {
			t.Fatal(err)
		}
		if err := w.ElementID(vehicle); err != nil {
			t.Fatal(err)
		}
		w.Uint32Capped(uint32(action), 4)
		if action == protocol.VehicleRequestOut {
			w.Uint32Capped(2, 2)
		}
		d.sent = nil
		if err := s.handleVehicleInOut(ctx, p, w.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	calls := 0
	cancel := true
	const name = "onVehicleStartExit"
	token := s.Events().AddHandler(name, func(e *CustomEvent) {
		calls++
		if e.Name != name || e.Source != protocol.ElementID(8) || e.Group == nil || len(s.groupPath(*e.Group)) != 1 || !reflect.DeepEqual(e.Arguments, []any{protocol.ElementID(7), 1, nil, 2}) {
			t.Fatalf("unexpected event: %+v", e)
		}
		if cancel {
			e.Cancel()
		}
	})
	if token == 0 || len(s.Events().Handlers(name)) != 1 {
		t.Fatal("missing handler")
	}
	send(protocol.VehicleRequestOut, 9)
	if calls != 0 {
		t.Fatal("invalid request triggered event")
	}
	send(protocol.VehicleRequestOut, 8)
	want, err := protocol.EncodeVehicleInOutReply(protocol.VehicleInOutReply{PedID: 7, VehicleID: 8, Seat: 1, Action: protocol.VehicleAttemptFailed, FailReason: protocol.VehicleAttemptFailScript})
	if err != nil || calls != 1 || len(d.sent) != 1 || !reflect.DeepEqual(d.sent[0].Payload, want.Payload) {
		t.Fatalf("cancel reply: %+v, calls %d, err %v", d.sent, calls, err)
	}
	send(protocol.VehicleNotifyOut, 8)
	if p.OccupiedVehicle != 8 || p.OccupiedSeat != 1 {
		t.Fatal("cancelled exit completed")
	}
	cancel = false
	for i := 0; i < 2; i++ {
		send(protocol.VehicleRequestOut, 8)
		send(protocol.VehicleNotifyOut, 8)
		if calls != 2 || p.OccupiedVehicle != protocol.InvalidElementID {
			t.Fatalf("exit %d failed, calls %d", i, calls)
		}
		if i == 0 {
			s.Events().RemoveHandler(token)
			p.OccupiedVehicle = 8
			p.OccupiedSeat = 1
		}
	}
}
