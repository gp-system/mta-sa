package event

import "github.com/gp-system/mta-sa/server"

const playerTriggerEventThresholdName = "onPlayerTriggerEventThreshold"

type PlayerTriggerEventThresholdEvent struct{ EventName string }

// OnPlayerTriggerEventThreshold returns ErrNotImplemented until the server emits this event.
func OnPlayerTriggerEventThreshold(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerTriggerEventThresholdEvent) error) (HandlerToken, error) {
	return register(ctx, playerTriggerEventThresholdName, fn == nil, nil)
}
