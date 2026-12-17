package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const vehicleStartEnterName = "onVehicleStartEnter"

type VehicleStartEnterEvent struct {
	Player protocol.ElementID
	Seat   byte
	Jacked protocol.ElementID
	Door   byte
}

// OnVehicleStartEnter returns ErrNotImplemented until the server emits this event.
func OnVehicleStartEnter(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *VehicleStartEnterEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleStartEnterName, fn == nil, nil)
}
