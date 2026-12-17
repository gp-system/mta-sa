package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerTargetName = "onPlayerTarget"

type PlayerTargetEvent struct{ Target protocol.ElementID }

// OnPlayerTarget returns ErrNotImplemented until the server emits this event.
func OnPlayerTarget(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerTargetEvent) error) (HandlerToken, error) {
	return register(ctx, playerTargetName, fn == nil, nil)
}
