package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerInvalidVehicleSyncName = "onPlayerInvalidVehicleSync"

type PlayerInvalidVehicleSyncEvent struct {
	Vehicle protocol.ElementID
	Reason  string
}

// OnPlayerInvalidVehicleSync returns ErrNotImplemented until the server emits this event.
func OnPlayerInvalidVehicleSync(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerInvalidVehicleSyncEvent) error) (HandlerToken, error) {
	return register(ctx, playerInvalidVehicleSyncName, fn == nil, nil)
}
