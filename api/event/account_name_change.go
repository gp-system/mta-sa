package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const accountNameChangeName = "onAccountNameChange"

type AccountNameChangeEvent struct {
	Account               AccountInfo
	PreviousName, NewName string
}

// OnAccountNameChange returns ErrNotImplemented until the server emits this event.
func OnAccountNameChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *AccountNameChangeEvent) error) (HandlerToken, error) {
	return register(ctx, accountNameChangeName, fn == nil, nil)
}
