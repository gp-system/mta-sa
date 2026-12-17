package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const pedVehicleEnterName = "onPedVehicleEnter"

type PedVehicleEnterEvent struct {
	Vehicle        server.Vehicle
	Seat           byte
	Jacked         protocol.ElementID
	ForcedByScript bool
}

// OnPedVehicleEnter returns ErrNotImplemented until the server emits this event.
func OnPedVehicleEnter(ctx server.Context, fn func(ctx server.Context, source server.Ped, e *PedVehicleEnterEvent) error) (HandlerToken, error) {
	return register(ctx, pedVehicleEnterName, fn == nil, nil)
}
