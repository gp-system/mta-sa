package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const accountRemoveName = "onAccountRemove"

type AccountRemoveEvent struct{ Account AccountInfo }

// OnAccountRemove returns ErrNotImplemented until the server emits this event.
func OnAccountRemove(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *AccountRemoveEvent) error) (HandlerToken, error) {
	return register(ctx, accountRemoveName, fn == nil, nil)
}
