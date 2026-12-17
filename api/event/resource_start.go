package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const resourceStartName = "onResourceStart"

type ResourceStartEvent struct{ Resource resource.Resource }

// OnResourceStart returns ErrNotImplemented until the server emits this event.
func OnResourceStart(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ResourceStartEvent) error) (HandlerToken, error) {
	return register(ctx, resourceStartName, fn == nil, nil)
}
