package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementStartSyncName = "onElementStartSync"

type ElementStartSyncEvent struct{ Syncer server.Player }

// OnElementStartSync returns ErrNotImplemented until the server emits this event.
func OnElementStartSync(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementStartSyncEvent) error) (HandlerToken, error) {
	return register(ctx, elementStartSyncName, fn == nil, nil)
}
