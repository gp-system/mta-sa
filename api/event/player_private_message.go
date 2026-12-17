package event

import "github.com/gp-system/mta-sa/server"

const playerPrivateMessageName = "onPlayerPrivateMessage"

type PlayerPrivateMessageEvent struct {
	Text   string
	Player server.Player
}

// OnPlayerPrivateMessage returns ErrNotImplemented until the server emits this event.
func OnPlayerPrivateMessage(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerPrivateMessageEvent) error) (HandlerToken, error) {
	return register(ctx, playerPrivateMessageName, fn == nil, nil)
}
