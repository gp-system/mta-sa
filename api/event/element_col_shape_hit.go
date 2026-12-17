package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementColShapeHitName = "onElementColShapeHit"

type ElementColShapeHitEvent struct {
	ColShape          server.ColShape
	MatchingDimension bool
}

// OnElementColShapeHit returns ErrNotImplemented until the server emits this event.
func OnElementColShapeHit(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementColShapeHitEvent) error) (HandlerToken, error) {
	return register(ctx, elementColShapeHitName, fn == nil, nil)
}
