package event

import (
	"testing"

	"github.com/gp-system/mta-sa/server"
)

func TestVehicleStartExitCancellation(t *testing.T) {
	p := server.Player{ID: 42}
	exit := &server.VehicleStartExitEvent{Vehicle: server.Vehicle{ID: 7}, Player: p, Seat: 1, Door: 2}
	vehicleStartExitHandler(func(_ server.Context, v server.Vehicle, e *server.VehicleStartExitEvent) error {
		if v.ID != 7 || e.Player.ID != 42 || e.Seat != 1 || e.Door != 2 {
			t.Error("bad exit")
		}
		return ErrCancel
	}).OnVehicleStartExit(exit)
	if !exit.Cancelled {
		t.Error("exit not cancelled")
	}
}
