package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const accountDataChangeName = "onAccountDataChange"

type AccountDataChangeEvent struct {
	Account AccountInfo
	Key     string
	Value   protocol.LuaValue
}

// OnAccountDataChange returns ErrNotImplemented until the server emits this event.
func OnAccountDataChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *AccountDataChangeEvent) error) (HandlerToken, error) {
	return register(ctx, accountDataChangeName, fn == nil, nil)
}
