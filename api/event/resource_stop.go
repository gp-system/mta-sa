package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const resourceStopName = "onResourceStop"

type ResourceStopEvent struct {
	Resource resource.Resource
	Deleted  bool
}

// OnResourceStop returns ErrNotImplemented until the server emits this event.
func OnResourceStop(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ResourceStopEvent) error) (HandlerToken, error) {
	return register(ctx, resourceStopName, fn == nil, nil)
}
