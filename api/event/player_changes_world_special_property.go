package event

import "github.com/gp-system/mta-sa/server"

const playerChangesWorldSpecialPropertyName = "onPlayerChangesWorldSpecialProperty"

type PlayerChangesWorldSpecialPropertyEvent struct {
	Property string
	Enabled  bool
}

// OnPlayerChangesWorldSpecialProperty returns ErrNotImplemented until the server emits this event.
func OnPlayerChangesWorldSpecialProperty(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerChangesWorldSpecialPropertyEvent) error) (HandlerToken, error) {
	return register(ctx, playerChangesWorldSpecialPropertyName, fn == nil, nil)
}
