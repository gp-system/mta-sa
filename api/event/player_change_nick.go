package event

import "github.com/gp-system/mta-sa/server"

const playerChangeNickName = "onPlayerChangeNick"

type PlayerChangeNickEvent struct {
	OldNick, NewNick string
	ManuallyChanged  bool
}

// OnPlayerChangeNick returns ErrNotImplemented until the server emits this event.
func OnPlayerChangeNick(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerChangeNickEvent) error) (HandlerToken, error) {
	return register(ctx, playerChangeNickName, fn == nil, nil)
}
