package event

import "github.com/gp-system/mta-sa/server"

const playerMuteName = "onPlayerMute"

// OnPlayerMute returns ErrNotImplemented until the server emits this event.
func OnPlayerMute(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerMuteName, fn == nil, nil)
}
