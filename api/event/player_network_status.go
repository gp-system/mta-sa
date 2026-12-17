package event

import "github.com/gp-system/mta-sa/server"

const playerNetworkStatusName = "onPlayerNetworkStatus"

type PlayerNetworkStatusEvent struct {
	Type  byte
	Ticks uint32
}

// OnPlayerNetworkStatus returns ErrNotImplemented until the server emits this event.
func OnPlayerNetworkStatus(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerNetworkStatusEvent) error) (HandlerToken, error) {
	return register(ctx, playerNetworkStatusName, fn == nil, nil)
}
