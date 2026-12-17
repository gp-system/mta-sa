package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerConnectName = "onPlayerConnect"

type PlayerConnectEvent struct {
	Nickname, IP, Username, Serial          string
	Version                                 uint32
	ClientVersion, NeonAccountID, DiscordID string
}

// OnPlayerConnect returns ErrNotImplemented until the server emits this event.
func OnPlayerConnect(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *PlayerConnectEvent) error) (HandlerToken, error) {
	return register(ctx, playerConnectName, fn == nil, nil)
}
