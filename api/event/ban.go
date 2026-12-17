package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const banName = "onBan"

type BanEvent struct{ Ban BanInfo }

// OnBan returns ErrNotImplemented until the server emits this event.
func OnBan(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *BanEvent) error) (HandlerToken, error) {
	return register(ctx, banName, fn == nil, nil)
}
