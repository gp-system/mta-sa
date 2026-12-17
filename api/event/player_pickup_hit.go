package event

import "github.com/gp-system/mta-sa/server"

const playerPickupHitName = "onPlayerPickupHit"

type PlayerPickupHitEvent struct{ Pickup server.Pickup }

// OnPlayerPickupHit returns ErrNotImplemented until the server emits this event.
func OnPlayerPickupHit(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerPickupHitEvent) error) (HandlerToken, error) {
	return register(ctx, playerPickupHitName, fn == nil, nil)
}
