package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerVehicleEnterName = "onPlayerVehicleEnter"

type PlayerVehicleEnterEvent struct {
	Vehicle        server.Vehicle
	Seat           byte
	Jacked         protocol.ElementID
	ForcedByScript bool
}

// OnPlayerVehicleEnter returns ErrNotImplemented until the server emits this event.
func OnPlayerVehicleEnter(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerVehicleEnterEvent) error) (HandlerToken, error) {
	return register(ctx, playerVehicleEnterName, fn == nil, nil)
}
