package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerQuitName = "onPlayerQuit"

type PlayerQuitEvent struct{ Cause protocol.PacketID }

func OnPlayerQuit(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerQuitEvent) error) (HandlerToken, error) {
	return register(ctx, playerQuitName, fn == nil, playerQuitHandler(fn))
}

type playerQuitHandler func(ctx server.Context, source server.Player, e *PlayerQuitEvent) error

func (fn playerQuitHandler) OnPlayerDisconnect(ctx server.Context, p server.Player, c protocol.PacketID) {
	finish(ctx, playerQuitName, fn(ctx, p, &PlayerQuitEvent{Cause: c}), nil)
}
