package event

import "github.com/gp-system/mta-sa/server"

const playerLoginName = "onPlayerLogin"

type PlayerLoginEvent struct {
	GuestAccount, Account AccountInfo
	AutoLogin             bool
}

// OnPlayerLogin returns ErrNotImplemented until the server emits this event.
func OnPlayerLogin(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerLoginEvent) error) (HandlerToken, error) {
	return register(ctx, playerLoginName, fn == nil, nil)
}
