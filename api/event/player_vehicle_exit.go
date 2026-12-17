package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerVehicleExitName = "onPlayerVehicleExit"

type PlayerVehicleExitEvent struct {
	Vehicle        server.Vehicle
	Seat           byte
	Jacker         protocol.ElementID
	ForcedByScript bool
}

// OnPlayerVehicleExit returns ErrNotImplemented until the server emits this event.
func OnPlayerVehicleExit(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerVehicleExitEvent) error) (HandlerToken, error) {
	return register(ctx, playerVehicleExitName, fn == nil, nil)
}
