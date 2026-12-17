package event

import "github.com/gp-system/mta-sa/server"

const vehicleStartExitName = "onVehicleStartExit"

func OnVehicleStartExit(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *server.VehicleStartExitEvent) error) (HandlerToken, error) {
	return register(ctx, vehicleStartExitName, fn == nil, vehicleStartExitHandler(fn))
}

type vehicleStartExitHandler func(ctx server.Context, source server.Vehicle, e *server.VehicleStartExitEvent) error

func (fn vehicleStartExitHandler) OnVehicleStartExit(e *server.VehicleStartExitEvent) {
	finish(e.Context, vehicleStartExitName, fn(e.Context, e.Vehicle, e), e.Cancel)
}
