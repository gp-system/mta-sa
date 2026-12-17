package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const accountCreateName = "onAccountCreate"

type AccountCreateEvent struct{ Account AccountInfo }

// OnAccountCreate returns ErrNotImplemented until the server emits this event.
func OnAccountCreate(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *AccountCreateEvent) error) (HandlerToken, error) {
	return register(ctx, accountCreateName, fn == nil, nil)
}
