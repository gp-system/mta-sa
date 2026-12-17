package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerContactName = "onPlayerContact"

type PlayerContactEvent struct{ Previous, Current protocol.ElementID }

// OnPlayerContact returns ErrNotImplemented until the server emits this event.
func OnPlayerContact(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerContactEvent) error) (HandlerToken, error) {
	return register(ctx, playerContactName, fn == nil, nil)
}
