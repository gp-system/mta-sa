package event

import "github.com/gp-system/mta-sa/server"

const playerACInfoName = "onPlayerACInfo"

type PlayerACInfoEvent struct {
	Codes       []int
	Size        uint32
	MD5, SHA256 string
}

// OnPlayerACInfo returns ErrNotImplemented until the server emits this event.
func OnPlayerACInfo(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerACInfoEvent) error) (HandlerToken, error) {
	return register(ctx, playerACInfoName, fn == nil, nil)
}
