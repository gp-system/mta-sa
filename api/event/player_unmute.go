package event

import "github.com/gp-system/mta-sa/server"

const playerUnmuteName = "onPlayerUnmute"

// OnPlayerUnmute returns ErrNotImplemented until the server emits this event.
func OnPlayerUnmute(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerUnmuteName, fn == nil, nil)
}
