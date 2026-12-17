package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerWastedName = "onPlayerWasted"

type PlayerWastedEvent = protocol.PlayerWasted

func OnPlayerWasted(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerWastedEvent) error) (HandlerToken, error) {
	return register(ctx, playerWastedName, fn == nil, playerWastedHandler(fn))
}

type playerWastedHandler func(ctx server.Context, source server.Player, e *PlayerWastedEvent) error

func (fn playerWastedHandler) OnPlayerWasted(ctx server.Context, p server.Player, w protocol.PlayerWasted) {
	finish(ctx, playerWastedName, fn(ctx, p, &w), nil)
}
