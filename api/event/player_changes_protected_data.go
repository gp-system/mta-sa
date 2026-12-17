package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerChangesProtectedDataName = "onPlayerChangesProtectedData"

type PlayerChangesProtectedDataEvent struct {
	Element protocol.ElementID
	Key     string
	Value   protocol.LuaValue
}

// OnPlayerChangesProtectedData returns ErrNotImplemented until the server emits this event.
func OnPlayerChangesProtectedData(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerChangesProtectedDataEvent) error) (HandlerToken, error) {
	return register(ctx, playerChangesProtectedDataName, fn == nil, nil)
}
