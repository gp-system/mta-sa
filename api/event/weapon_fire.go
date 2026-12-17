package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const weaponFireName = "onWeaponFire"

type WeaponFireEvent struct{ Player server.Player }

// OnWeaponFire returns ErrNotImplemented until the server emits this event.
func OnWeaponFire(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *WeaponFireEvent) error) (HandlerToken, error) {
	return register(ctx, weaponFireName, fn == nil, nil)
}
