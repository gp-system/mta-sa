package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerInvalidVehicleExplosionName = "onPlayerInvalidVehicleExplosion"

type PlayerInvalidVehicleExplosionEvent struct {
	Vehicle protocol.ElementID
	Reason  string
}

// OnPlayerInvalidVehicleExplosion returns ErrNotImplemented until the server emits this event.
func OnPlayerInvalidVehicleExplosion(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerInvalidVehicleExplosionEvent) error) (HandlerToken, error) {
	return register(ctx, playerInvalidVehicleExplosionName, fn == nil, nil)
}
