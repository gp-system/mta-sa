package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const resourceLoadStateChangeName = "onResourceLoadStateChange"

type ResourceLoadStateChangeEvent struct {
	Resource           resource.Resource
	OldState, NewState string
}

// OnResourceLoadStateChange returns ErrNotImplemented until the server emits this event.
func OnResourceLoadStateChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ResourceLoadStateChangeEvent) error) (HandlerToken, error) {
	return register(ctx, resourceLoadStateChangeName, fn == nil, nil)
}
