package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementDataChangeName = "onElementDataChange"

type ElementDataChangeEvent struct {
	Key                string
	OldValue, NewValue protocol.LuaValue
}

// OnElementDataChange returns ErrNotImplemented until the server emits this event.
func OnElementDataChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementDataChangeEvent) error) (HandlerToken, error) {
	return register(ctx, elementDataChangeName, fn == nil, nil)
}
