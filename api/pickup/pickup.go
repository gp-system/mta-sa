package pickup

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

type CreateOptions = server.PickupOptions
type Type = server.PickupType

const (
	Health = server.PickupHealth
	Armor  = server.PickupArmor
	Weapon = server.PickupWeapon
	Custom = server.PickupCustom
)

func Create(ctx server.Context, opts CreateOptions) (server.Pickup, error) {
	return engine.MustFromContext(ctx).CreatePickup(opts)
}
func RespawnInterval(ctx server.Context, id protocol.ElementID) (time.Duration, bool) {
	return engine.MustFromContext(ctx).GetPickupRespawnInterval(id)
}
func SetRespawnInterval(ctx server.Context, id protocol.ElementID, interval time.Duration) error {
	return engine.MustFromContext(ctx).SetPickupRespawnInterval(id, interval)
}
func IsSpawned(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPickupSpawned(id)
}
func Use(ctx server.Context, id, ped protocol.ElementID) error {
	return engine.MustFromContext(ctx).UsePickup(ctx, id, ped)
}
func Ammo(ctx server.Context, id protocol.ElementID) (uint16, bool) {
	return engine.MustFromContext(ctx).GetPickupAmmo(id)
}
func Amount(ctx server.Context, id protocol.ElementID) (float32, bool) {
	return engine.MustFromContext(ctx).GetPickupAmount(id)
}
func PickupType(ctx server.Context, id protocol.ElementID) (server.PickupType, bool) {
	return engine.MustFromContext(ctx).GetPickupType(id)
}
func SetType(ctx server.Context, id protocol.ElementID, pickupType server.PickupType, amount float32, weapon byte, ammo uint16) error {
	return engine.MustFromContext(ctx).SetPickupType(id, pickupType, amount, weapon, ammo)
}
func WeaponType(ctx server.Context, id protocol.ElementID) (byte, bool) {
	return engine.MustFromContext(ctx).GetPickupWeapon(id)
}
