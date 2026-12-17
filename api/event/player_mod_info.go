package event

import "github.com/gp-system/mta-sa/server"

const playerModInfoName = "onPlayerModInfo"

type ModItem struct {
	ID        uint32
	Name, MD5 string
}

type PlayerModInfoEvent struct {
	Filename string
	Items    []ModItem
}

// OnPlayerModInfo returns ErrNotImplemented until the server emits this event.
func OnPlayerModInfo(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerModInfoEvent) error) (HandlerToken, error) {
	return register(ctx, playerModInfoName, fn == nil, nil)
}
