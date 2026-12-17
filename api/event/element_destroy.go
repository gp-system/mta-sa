package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementDestroyName = "onElementDestroy"

// OnElementDestroy returns ErrNotImplemented until the server emits this event.
func OnElementDestroy(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID) error) (HandlerToken, error) {
	return register(ctx, elementDestroyName, fn == nil, nil)
}
