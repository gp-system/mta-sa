package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementModelChangeName = "onElementModelChange"

type ElementModelChangeEvent struct{ OldModel, NewModel uint16 }

// OnElementModelChange returns ErrNotImplemented until the server emits this event.
func OnElementModelChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementModelChangeEvent) error) (HandlerToken, error) {
	return register(ctx, elementModelChangeName, fn == nil, nil)
}
