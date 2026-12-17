package event

import "github.com/gp-system/mta-sa/server"

const pickupHitName = "onPickupHit"

func OnPickupHit(ctx server.Context, fn func(ctx server.Context, source server.Pickup, e *server.PickupEvent) error) (HandlerToken, error) {
	return register(ctx, pickupHitName, fn == nil, pickupHitHandler(fn))
}

type pickupHitHandler func(ctx server.Context, source server.Pickup, e *server.PickupEvent) error

func (fn pickupHitHandler) OnPickupHit(e *server.PickupEvent) {
	finish(e.Context, pickupHitName, fn(e.Context, e.Pickup, e), e.Cancel)
}
func (pickupHitHandler) OnPickupLeave(*server.PickupEvent) {}
func (pickupHitHandler) OnPickupUse(*server.PickupEvent)   {}
func (pickupHitHandler) OnPickupSpawn(*server.PickupEvent) {}
