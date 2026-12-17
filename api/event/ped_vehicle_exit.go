package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const pedVehicleExitName = "onPedVehicleExit"

type PedVehicleExitEvent struct {
	Vehicle        server.Vehicle
	Seat           byte
	Jacker         protocol.ElementID
	ForcedByScript bool
}

// OnPedVehicleExit returns ErrNotImplemented until the server emits this event.
func OnPedVehicleExit(ctx server.Context, fn func(ctx server.Context, source server.Ped, e *PedVehicleExitEvent) error) (HandlerToken, error) {
	return register(ctx, pedVehicleExitName, fn == nil, nil)
}
