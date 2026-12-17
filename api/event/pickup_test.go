package event

import (
	"testing"

	"github.com/gp-system/mta-sa/server"
)

func TestPickupAdapters(t *testing.T) {
	e := &server.PickupEvent{Pickup: server.Pickup{ID: 9}, Player: server.Player{ID: 5}}
	calls := 0
	check := func(_ server.Context, p server.Pickup, data *server.PickupEvent) error {
		calls++
		if p.ID != 9 || data != e {
			t.Error("wrong pickup")
		}
		return nil
	}
	handlers := []server.PickupHandler{pickupHitHandler(check), pickupLeaveHandler(check), pickupUseHandler(check), pickupSpawnHandler(func(c server.Context, p server.Pickup) error { return check(c, p, e) })}
	for _, h := range handlers {
		h.OnPickupHit(e)
		h.OnPickupLeave(e)
		h.OnPickupUse(e)
		h.OnPickupSpawn(e)
	}
	if calls != 4 {
		t.Errorf("calls %d", calls)
	}
}
