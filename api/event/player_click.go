package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerClickName = "onPlayerClick"

type PlayerClickEvent struct {
	Button, State    string
	Element          protocol.ElementID
	Position         protocol.Vector3
	CursorX, CursorY float32
}

// OnPlayerClick returns ErrNotImplemented until the server emits this event.
func OnPlayerClick(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerClickEvent) error) (HandlerToken, error) {
	return register(ctx, playerClickName, fn == nil, nil)
}
