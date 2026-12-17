package event

import "github.com/gp-system/mta-sa/server"

const playerJoinName = "onPlayerJoin"

func OnPlayerJoin(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerJoinName, fn == nil, playerJoinHandler(fn))
}

type playerJoinHandler func(ctx server.Context, source server.Player) error

func (fn playerJoinHandler) OnPlayerJoin(ctx server.Context, p server.Player) {
	finish(ctx, playerJoinName, fn(ctx, p), nil)
}
