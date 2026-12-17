package event

import "github.com/gp-system/mta-sa/server"

const pedWeaponSwitchName = "onPedWeaponSwitch"

type PedWeaponSwitchEvent struct{ Previous, Current byte }

// OnPedWeaponSwitch returns ErrNotImplemented until the server emits this event.
func OnPedWeaponSwitch(ctx server.Context, fn func(ctx server.Context, source server.Ped, e *PedWeaponSwitchEvent) error) (HandlerToken, error) {
	return register(ctx, pedWeaponSwitchName, fn == nil, nil)
}
