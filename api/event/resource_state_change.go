package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const resourceStateChangeName = "onResourceStateChange"

type ResourceStateChangeEvent struct {
	Resource           resource.Resource
	OldState, NewState string
}

// OnResourceStateChange returns ErrNotImplemented until the server emits this event.
func OnResourceStateChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ResourceStateChangeEvent) error) (HandlerToken, error) {
	return register(ctx, resourceStateChangeName, fn == nil, nil)
}
