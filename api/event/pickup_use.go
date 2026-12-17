package event

import "github.com/gp-system/mta-sa/server"

const pickupUseName = "onPickupUse"

func OnPickupUse(ctx server.Context, fn func(ctx server.Context, source server.Pickup, e *server.PickupEvent) error) (HandlerToken, error) {
	return register(ctx, pickupUseName, fn == nil, pickupUseHandler(fn))
}

type pickupUseHandler func(ctx server.Context, source server.Pickup, e *server.PickupEvent) error

func (fn pickupUseHandler) OnPickupUse(e *server.PickupEvent) {
	finish(e.Context, pickupUseName, fn(e.Context, e.Pickup, e), e.Cancel)
}
func (pickupUseHandler) OnPickupHit(*server.PickupEvent)   {}
func (pickupUseHandler) OnPickupLeave(*server.PickupEvent) {}
func (pickupUseHandler) OnPickupSpawn(*server.PickupEvent) {}
