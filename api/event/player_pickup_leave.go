package event

import "github.com/gp-system/mta-sa/server"

const playerPickupLeaveName = "onPlayerPickupLeave"

type PlayerPickupLeaveEvent struct{ Pickup server.Pickup }

// OnPlayerPickupLeave returns ErrNotImplemented until the server emits this event.
func OnPlayerPickupLeave(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerPickupLeaveEvent) error) (HandlerToken, error) {
	return register(ctx, playerPickupLeaveName, fn == nil, nil)
}
