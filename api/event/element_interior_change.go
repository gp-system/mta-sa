package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementInteriorChangeName = "onElementInteriorChange"

type ElementInteriorChangeEvent struct{ OldInterior, NewInterior byte }

// OnElementInteriorChange returns ErrNotImplemented until the server emits this event.
func OnElementInteriorChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementInteriorChangeEvent) error) (HandlerToken, error) {
	return register(ctx, elementInteriorChangeName, fn == nil, nil)
}
