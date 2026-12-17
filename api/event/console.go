package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const consoleName = "onConsole"

type ConsoleEvent struct{ Text string }

// OnConsole returns ErrNotImplemented until the server emits this event.
func OnConsole(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ConsoleEvent) error) (HandlerToken, error) {
	return register(ctx, consoleName, fn == nil, nil)
}
