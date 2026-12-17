package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const vehicleExplodeName = "onVehicleExplode"

type VehicleExplodeEvent struct {
	WithExplosion bool
	Player        protocol.ElementID
}

// OnVehicleExplode returns ErrNotImplemented until the server emits this event.
func OnVehicleExplode(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *VehicleExplodeEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleExplodeName, fn == nil, nil)
}
