package event

import "github.com/gp-system/mta-sa/server"

const pickupSpawnName = "onPickupSpawn"

func OnPickupSpawn(ctx server.Context, fn func(ctx server.Context, source server.Pickup) error) (HandlerToken, error) {
	return register(ctx, pickupSpawnName, fn == nil, pickupSpawnHandler(fn))
}

type pickupSpawnHandler func(ctx server.Context, source server.Pickup) error

func (fn pickupSpawnHandler) OnPickupSpawn(e *server.PickupEvent) {
	finish(e.Context, pickupSpawnName, fn(e.Context, e.Pickup), nil)
}
func (pickupSpawnHandler) OnPickupHit(*server.PickupEvent)   {}
func (pickupSpawnHandler) OnPickupLeave(*server.PickupEvent) {}
func (pickupSpawnHandler) OnPickupUse(*server.PickupEvent)   {}
