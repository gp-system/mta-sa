package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const debugMessageName = "onDebugMessage"

type DebugMessageEvent struct {
	Message          string
	Level            int
	File             string
	Line             int
	Red, Green, Blue byte
}

// OnDebugMessage returns ErrNotImplemented until the server emits this event.
func OnDebugMessage(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *DebugMessageEvent) error) (HandlerToken, error) {
	return register(ctx, debugMessageName, fn == nil, nil)
}
