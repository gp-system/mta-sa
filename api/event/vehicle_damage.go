package event

import "github.com/gp-system/mta-sa/server"

const vehicleDamageName = "onVehicleDamage"

type VehicleDamageEvent struct{ Loss float32 }

// OnVehicleDamage returns ErrNotImplemented until the server emits this event.
func OnVehicleDamage(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *VehicleDamageEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleDamageName, fn == nil, nil)
}
