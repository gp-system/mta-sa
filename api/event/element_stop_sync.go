package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementStopSyncName = "onElementStopSync"

type ElementStopSyncEvent struct{ Syncer server.Player }

// OnElementStopSync returns ErrNotImplemented until the server emits this event.
func OnElementStopSync(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementStopSyncEvent) error) (HandlerToken, error) {
	return register(ctx, elementStopSyncName, fn == nil, nil)
}
