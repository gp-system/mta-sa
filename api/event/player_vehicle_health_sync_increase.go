package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerVehicleHealthSyncIncreaseName = "onPlayerVehicleHealthSyncIncrease"

type PlayerVehicleHealthSyncIncreaseEvent struct {
	Vehicle                       protocol.ElementID
	CurrentHealth, ReportedHealth float32
}

// OnPlayerVehicleHealthSyncIncrease returns ErrNotImplemented until the server emits this event.
func OnPlayerVehicleHealthSyncIncrease(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerVehicleHealthSyncIncreaseEvent) error) (HandlerToken, error) {
	return register(ctx, playerVehicleHealthSyncIncreaseName, fn == nil, nil)
}
