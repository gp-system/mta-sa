package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const unbanName = "onUnban"

type UnbanEvent struct{ Ban BanInfo }

// OnUnban returns ErrNotImplemented until the server emits this event.
func OnUnban(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *UnbanEvent) error) (HandlerToken, error) {
	return register(ctx, unbanName, fn == nil, nil)
}
