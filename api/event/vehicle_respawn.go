package event

import "github.com/gp-system/mta-sa/server"

const vehicleRespawnName = "onVehicleRespawn"

type VehicleRespawnEvent struct{ Exploded bool }

// OnVehicleRespawn returns ErrNotImplemented until the server emits this event.
func OnVehicleRespawn(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *VehicleRespawnEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleRespawnName, fn == nil, nil)
}
