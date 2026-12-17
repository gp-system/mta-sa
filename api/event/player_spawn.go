package event

import "github.com/gp-system/mta-sa/server"

const playerSpawnName = "onPlayerSpawn"

func OnPlayerSpawn(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerSpawnName, fn == nil, playerSpawnHandler(fn))
}

type playerSpawnHandler func(ctx server.Context, source server.Player) error

func (fn playerSpawnHandler) OnPlayerSpawn(ctx server.Context, p server.Player) {
	finish(ctx, playerSpawnName, fn(ctx, p), nil)
}
