package weapon

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type State = server.WeaponState
type GiveOptions = server.GiveWeaponOptions

// GTA:SA weapon IDs accepted by MTA gameplay APIs.
const (
	Fist         = 0
	BrassKnuckle = 1

	GolfClub    = 2
	Nightstick  = 3
	Knife       = 4
	BaseballBat = 5
	Shovel      = 6
	PoolCue     = 7
	Katana      = 8
	Chainsaw    = 9

	Dildo          = 10
	PurpleDildo    = 11
	Vibrator       = 12
	SilverVibrator = 13
	Flower         = 14
	Cane           = 15

	Grenade = 16
	TearGas = 17
	Molotov = 18

	Colt45         = 22
	SilencedPistol = 23
	DesertEagle    = 24

	Shotgun        = 25
	SawnOffShotgun = 26
	CombatShotgun  = 27

	Uzi   = 28
	MP5   = 29
	AK47  = 30
	M4    = 31
	Tec9  = 32
	Rifle = 33

	SniperRifle               = 34
	RocketLauncher            = 35
	HeatSeekingRocketLauncher = 36
	Flamethrower              = 37
	Minigun                   = 38
	SatchelCharge             = 39
	Detonator                 = 40
	SprayCan                  = 41
	FireExtinguisher          = 42
	Camera                    = 43
	NightVisionGoggles        = 44
	InfraredGoggles           = 45
	Parachute                 = 46
)

func PedWeapon(ctx server.Context, ped protocol.ElementID, slot byte) (byte, bool) {
	return engine.MustFromContext(ctx).GetPedWeapon(ped, slot)
}
func SetPedWeapon(ctx server.Context, ped protocol.ElementID, slot byte, weapon server.WeaponState) error {
	return engine.MustFromContext(ctx).SetPedWeapon(ped, slot, weapon)
}
func GiveFor(ctx server.Context, recipients []transport.ClientID, ped protocol.ElementID, opts GiveOptions) error {
	return engine.MustFromContext(ctx).GivePedWeaponFor(recipients, ped, opts)
}
func PedAmmoInClip(ctx server.Context, ped protocol.ElementID, slot byte) (uint16, bool) {
	return engine.MustFromContext(ctx).GetPedAmmoInClip(ped, slot)
}
func PedTotalAmmo(ctx server.Context, ped protocol.ElementID, slot byte) (uint16, bool) {
	return engine.MustFromContext(ctx).GetPedTotalAmmo(ped, slot)
}
func PedWeaponSlot(ctx server.Context, ped protocol.ElementID) (byte, bool) {
	return engine.MustFromContext(ctx).GetPedWeaponSlot(ped)
}
func SetPedWeaponSlot(ctx server.Context, ped protocol.ElementID, slot byte) error {
	return engine.MustFromContext(ctx).SetPedWeaponSlot(ped, slot)
}
