package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const vehicleEnterName = "onVehicleEnter"

type VehicleEnterEvent struct {
	Player         protocol.ElementID
	Seat           byte
	Jacked         protocol.ElementID
	ForcedByScript bool
}

// OnVehicleEnter returns ErrNotImplemented until the server emits this event.
func OnVehicleEnter(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *VehicleEnterEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleEnterName, fn == nil, nil)
}
