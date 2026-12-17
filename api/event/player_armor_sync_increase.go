package event

import "github.com/gp-system/mta-sa/server"

const playerArmorSyncIncreaseName = "onPlayerArmorSyncIncrease"

type PlayerArmorSyncIncreaseEvent struct{ CurrentArmor, ReportedArmor float32 }

// OnPlayerArmorSyncIncrease returns ErrNotImplemented until the server emits this event.
func OnPlayerArmorSyncIncrease(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerArmorSyncIncreaseEvent) error) (HandlerToken, error) {
	return register(ctx, playerArmorSyncIncreaseName, fn == nil, nil)
}
