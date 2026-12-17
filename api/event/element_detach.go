package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementDetachName = "onElementDetach"

type ElementDetachEvent struct {
	Parent             protocol.ElementID
	Position, Rotation protocol.Vector3
}

// OnElementDetach returns ErrNotImplemented until the server emits this event.
func OnElementDetach(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementDetachEvent) error) (HandlerToken, error) {
	return register(ctx, elementDetachName, fn == nil, nil)
}
