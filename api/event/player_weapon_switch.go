package event

import "github.com/gp-system/mta-sa/server"

const playerWeaponSwitchName = "onPlayerWeaponSwitch"

type PlayerWeaponSwitchEvent struct{ Previous, Current byte }

// OnPlayerWeaponSwitch returns ErrNotImplemented until the server emits this event.
func OnPlayerWeaponSwitch(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerWeaponSwitchEvent) error) (HandlerToken, error) {
	return register(ctx, playerWeaponSwitchName, fn == nil, nil)
}
