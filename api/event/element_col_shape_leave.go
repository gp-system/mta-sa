package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementColShapeLeaveName = "onElementColShapeLeave"

type ElementColShapeLeaveEvent struct {
	ColShape          server.ColShape
	MatchingDimension bool
}

// OnElementColShapeLeave returns ErrNotImplemented until the server emits this event.
func OnElementColShapeLeave(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementColShapeLeaveEvent) error) (HandlerToken, error) {
	return register(ctx, elementColShapeLeaveName, fn == nil, nil)
}
