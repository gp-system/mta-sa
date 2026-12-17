package event

import "github.com/gp-system/mta-sa/server"

const pedWeaponReloadName = "onPedWeaponReload"

type PedWeaponReloadEvent struct {
	Weapon     byte
	Clip, Ammo uint16
}

// OnPedWeaponReload returns ErrNotImplemented until the server emits this event.
func OnPedWeaponReload(ctx server.Context, fn func(ctx server.Context, source server.Ped, e *PedWeaponReloadEvent) error) (HandlerToken, error) {
	return register(ctx, pedWeaponReloadName, fn == nil, nil)
}
