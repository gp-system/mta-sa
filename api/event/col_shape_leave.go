package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const colShapeLeaveName = "onColShapeLeave"

type ColShapeLeaveEvent struct {
	Entity            protocol.ElementID
	MatchingDimension bool
}

// OnColShapeLeave returns ErrNotImplemented until the server emits this event.
func OnColShapeLeave(ctx server.Context, fn func(ctx server.Context, source server.ColShape, e *ColShapeLeaveEvent) error) (HandlerToken, error) {
	return register(ctx, colShapeLeaveName, fn == nil, nil)
}
