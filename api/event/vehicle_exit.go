package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const vehicleExitName = "onVehicleExit"

type VehicleExitEvent struct {
	Player         protocol.ElementID
	Seat           byte
	Jacker         protocol.ElementID
	ForcedByScript bool
}

// OnVehicleExit returns ErrNotImplemented until the server emits this event.
func OnVehicleExit(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *VehicleExitEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleExitName, fn == nil, nil)
}
