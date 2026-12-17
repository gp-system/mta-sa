package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const colShapeHitName = "onColShapeHit"

type ColShapeHitEvent struct {
	Entity            protocol.ElementID
	MatchingDimension bool
}

// OnColShapeHit returns ErrNotImplemented until the server emits this event.
func OnColShapeHit(ctx server.Context, fn func(ctx server.Context, source server.ColShape, e *ColShapeHitEvent) error) (HandlerToken, error) {
	return register(ctx, colShapeHitName, fn == nil, nil)
}
