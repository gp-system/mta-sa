package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerWeaponFireName = "onPlayerWeaponFire"

type PlayerWeaponFireEvent struct {
	Weapon     byte
	End, Start protocol.Vector3
	HitElement protocol.ElementID
}

func OnPlayerWeaponFire(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerWeaponFireEvent) error) (HandlerToken, error) {
	return register(ctx, playerWeaponFireName, fn == nil, fireHandler(fn))
}

type fireHandler func(server.Context, server.Player, *PlayerWeaponFireEvent) error

func (fn fireHandler) OnPlayerWeaponFire(ctx server.Context, p server.Player, b protocol.BulletSync) {
	finish(ctx, playerWeaponFireName, fn(ctx, p, &PlayerWeaponFireEvent{Weapon: b.Weapon, Start: b.Start, End: b.End, HitElement: b.HitElement}), nil)
}
