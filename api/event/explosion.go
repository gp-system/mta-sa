package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const explosionName = "onExplosion"

type ExplosionEvent struct {
	Position protocol.Vector3
	Type     byte
	Origin   protocol.ElementID
}

// OnExplosion returns ErrNotImplemented until the server emits this event.
func OnExplosion(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *ExplosionEvent) error) (HandlerToken, error) {
	return register(ctx, explosionName, fn == nil, nil)
}
