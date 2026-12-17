package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementDimensionChangeName = "onElementDimensionChange"

type ElementDimensionChangeEvent struct{ OldDimension, NewDimension uint16 }

// OnElementDimensionChange returns ErrNotImplemented until the server emits this event.
func OnElementDimensionChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementDimensionChangeEvent) error) (HandlerToken, error) {
	return register(ctx, elementDimensionChangeName, fn == nil, nil)
}
