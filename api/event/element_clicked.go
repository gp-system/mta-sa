package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const elementClickedName = "onElementClicked"

type ElementClickedEvent struct {
	Button, State string
	Clicker       server.Player
	Position      protocol.Vector3
}

// OnElementClicked returns ErrNotImplemented until the server emits this event.
func OnElementClicked(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ElementClickedEvent) error) (HandlerToken, error) {
	return register(ctx, elementClickedName, fn == nil, nil)
}
