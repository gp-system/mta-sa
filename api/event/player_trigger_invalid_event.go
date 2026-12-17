package event

import "github.com/gp-system/mta-sa/server"

const playerTriggerInvalidEventName = "onPlayerTriggerInvalidEvent"

type PlayerTriggerInvalidEventEvent struct {
	EventName         string
	IsAdded, IsRemote bool
}

// OnPlayerTriggerInvalidEvent returns ErrNotImplemented until the server emits this event.
func OnPlayerTriggerInvalidEvent(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerTriggerInvalidEventEvent) error) (HandlerToken, error) {
	return register(ctx, playerTriggerInvalidEventName, fn == nil, nil)
}
