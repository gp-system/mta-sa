package event

import "github.com/gp-system/mta-sa/server"

const pedDamageName = "onPedDamage"

type PedDamageEvent struct{ Loss float32 }

// OnPedDamage returns ErrNotImplemented until the server emits this event.
func OnPedDamage(ctx server.Context, fn func(ctx server.Context, source server.Ped, e *PedDamageEvent) error) (HandlerToken, error) {
	return register(ctx, pedDamageName, fn == nil, nil)
}
