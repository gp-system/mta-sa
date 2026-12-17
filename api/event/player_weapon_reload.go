package event

import "github.com/gp-system/mta-sa/server"

const playerWeaponReloadName = "onPlayerWeaponReload"

type PlayerWeaponReloadEvent struct {
	Weapon     byte
	Clip, Ammo uint16
}

// OnPlayerWeaponReload returns ErrNotImplemented until the server emits this event.
func OnPlayerWeaponReload(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerWeaponReloadEvent) error) (HandlerToken, error) {
	return register(ctx, playerWeaponReloadName, fn == nil, nil)
}
