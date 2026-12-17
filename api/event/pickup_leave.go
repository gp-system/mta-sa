package event

import "github.com/gp-system/mta-sa/server"

const pickupLeaveName = "onPickupLeave"

func OnPickupLeave(ctx server.Context, fn func(ctx server.Context, source server.Pickup, e *server.PickupEvent) error) (HandlerToken, error) {
	return register(ctx, pickupLeaveName, fn == nil, pickupLeaveHandler(fn))
}

type pickupLeaveHandler func(ctx server.Context, source server.Pickup, e *server.PickupEvent) error

func (fn pickupLeaveHandler) OnPickupLeave(e *server.PickupEvent) {
	finish(e.Context, pickupLeaveName, fn(e.Context, e.Pickup, e), nil)
}
func (pickupLeaveHandler) OnPickupHit(*server.PickupEvent)   {}
func (pickupLeaveHandler) OnPickupUse(*server.PickupEvent)   {}
func (pickupLeaveHandler) OnPickupSpawn(*server.PickupEvent) {}
