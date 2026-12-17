package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementAttachName = "onElementAttach"

type ElementAttachEvent struct {
	Parent           protocol.ElementID
	Offset, Rotation protocol.Vector3
}

// OnElementAttach returns ErrNotImplemented until the server emits this event.
func OnElementAttach(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementAttachEvent) error) (HandlerToken, error) {
	return register(ctx, elementAttachName, fn == nil, nil)
}
