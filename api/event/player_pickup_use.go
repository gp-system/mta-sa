package event

import "github.com/gp-system/mta-sa/server"

const playerPickupUseName = "onPlayerPickupUse"

type PlayerPickupUseEvent struct{ Pickup server.Pickup }

// OnPlayerPickupUse returns ErrNotImplemented until the server emits this event.
func OnPlayerPickupUse(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerPickupUseEvent) error) (HandlerToken, error) {
	return register(ctx, playerPickupUseName, fn == nil, nil)
}
