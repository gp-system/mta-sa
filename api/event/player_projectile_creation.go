package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerProjectileCreationName = "onPlayerProjectileCreation"

type PlayerProjectileCreationEvent struct {
	WeaponType         byte
	Position           protocol.Vector3
	Force              float32
	Target             protocol.ElementID
	Rotation, Velocity protocol.Vector3
}

// OnPlayerProjectileCreation returns ErrNotImplemented until the server emits this event.
func OnPlayerProjectileCreation(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerProjectileCreationEvent) error) (HandlerToken, error) {
	return register(ctx, playerProjectileCreationName, fn == nil, nil)
}
