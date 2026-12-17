package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const resourcePreStartName = "onResourcePreStart"

type ResourcePreStartEvent struct{ Resource resource.Resource }

// OnResourcePreStart returns ErrNotImplemented until the server emits this event.
func OnResourcePreStart(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ResourcePreStartEvent) error) (HandlerToken, error) {
	return register(ctx, resourcePreStartName, fn == nil, nil)
}
