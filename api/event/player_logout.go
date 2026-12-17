package event

import "github.com/gp-system/mta-sa/server"

const playerLogoutName = "onPlayerLogout"

type PlayerLogoutEvent struct {
	GuestAccount, Account AccountInfo
	AutoLogin             bool
}

// OnPlayerLogout returns ErrNotImplemented until the server emits this event.
func OnPlayerLogout(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerLogoutEvent) error) (HandlerToken, error) {
	return register(ctx, playerLogoutName, fn == nil, nil)
}
