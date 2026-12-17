package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const pedWastedName = "onPedWasted"

type PedWastedEvent struct {
	protocol.PlayerWasted
	IsStealth bool
}

// OnPedWasted returns ErrNotImplemented until the server emits this event.
func OnPedWasted(ctx server.Context, fn func(ctx server.Context, source server.Ped, e *PedWastedEvent) error) (HandlerToken, error) {
	return register(ctx, pedWastedName, fn == nil, nil)
}
