package event

import "github.com/gp-system/mta-sa/server"

const playerBanName = "onPlayerBan"

type PlayerBanEvent struct{ Ban BanInfo }

// OnPlayerBan returns ErrNotImplemented until the server emits this event.
func OnPlayerBan(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerBanEvent) error) (HandlerToken, error) {
	return register(ctx, playerBanName, fn == nil, nil)
}
