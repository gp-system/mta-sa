package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerTeleportName = "onPlayerTeleport"

type PlayerTeleportEvent struct{ Previous, Current protocol.Vector3 }

// OnPlayerTeleport returns ErrNotImplemented until the server emits this event.
func OnPlayerTeleport(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerTeleportEvent) error) (HandlerToken, error) {
	return register(ctx, playerTeleportName, fn == nil, nil)
}
