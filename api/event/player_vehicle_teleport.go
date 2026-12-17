package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerVehicleTeleportName = "onPlayerVehicleTeleport"

type PlayerVehicleTeleportEvent struct {
	Vehicle           protocol.ElementID
	Previous, Current protocol.Vector3
}

// OnPlayerVehicleTeleport returns ErrNotImplemented until the server emits this event.
func OnPlayerVehicleTeleport(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerVehicleTeleportEvent) error) (HandlerToken, error) {
	return register(ctx, playerVehicleTeleportName, fn == nil, nil)
}
