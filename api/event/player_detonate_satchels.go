package event

import "github.com/gp-system/mta-sa/server"

const playerDetonateSatchelsName = "onPlayerDetonateSatchels"

// OnPlayerDetonateSatchels returns ErrNotImplemented until the server emits this event.
func OnPlayerDetonateSatchels(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerDetonateSatchelsName, fn == nil, nil)
}
