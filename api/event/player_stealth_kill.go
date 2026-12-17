package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerStealthKillName = "onPlayerStealthKill"

type PlayerStealthKillEvent struct{ Target protocol.ElementID }

// OnPlayerStealthKill returns ErrNotImplemented until the server emits this event.
func OnPlayerStealthKill(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerStealthKillEvent) error) (HandlerToken, error) {
	return register(ctx, playerStealthKillName, fn == nil, nil)
}
