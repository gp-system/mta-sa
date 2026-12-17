package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerDamageName = "onPlayerDamage"

type PlayerDamageEvent struct {
	Attacker         protocol.ElementID
	Weapon, BodyPart byte
	Loss             float32
}

// OnPlayerDamage returns ErrNotImplemented until the server emits this event.
func OnPlayerDamage(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerDamageEvent) error) (HandlerToken, error) {
	return register(ctx, playerDamageName, fn == nil, nil)
}
