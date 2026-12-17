package event

import "github.com/gp-system/mta-sa/server"

const playerHealthSyncIncreaseName = "onPlayerHealthSyncIncrease"

type PlayerHealthSyncIncreaseEvent struct{ CurrentHealth, ReportedHealth float32 }

// OnPlayerHealthSyncIncrease returns ErrNotImplemented until the server emits this event.
func OnPlayerHealthSyncIncrease(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerHealthSyncIncreaseEvent) error) (HandlerToken, error) {
	return register(ctx, playerHealthSyncIncreaseName, fn == nil, nil)
}
