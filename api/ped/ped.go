package ped

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type CreateOptions struct {
	GroupID         server.GroupID
	Model           uint16
	X, Y, Z         float32
	RotationDegrees float32
}

type Animation = server.PedAnimation
type Clothes = server.PedClothes
type WeaponState = server.WeaponState

func Create(ctx server.Context, opts CreateOptions) (server.Ped, error) {
	return engine.MustFromContext(ctx).CreatePed(opts.Model, opts.X, opts.Y, opts.Z, opts.RotationDegrees, opts.GroupID)
}

func ValidModels() []uint16          { return server.GetValidPedModels() }
func IsValidModel(model uint16) bool { return server.IsValidPedModel(model) }

func Gravity(ctx server.Context, id protocol.ElementID) (float32, bool) {
	return engine.MustFromContext(ctx).GetPedGravity(id)
}
func SetGravity(ctx server.Context, id protocol.ElementID, value float32) error {
	return engine.MustFromContext(ctx).SetPedGravity(id, value)
}
func ReloadWeapon(ctx server.Context, id protocol.ElementID) error {
	return engine.MustFromContext(ctx).ReloadPedWeapon(id)
}
func SetChoking(ctx server.Context, id protocol.ElementID, choking bool) error {
	return engine.MustFromContext(ctx).SetPedChoking(id, choking)
}
func SetWearingJetpack(ctx server.Context, id protocol.ElementID, wearing bool) error {
	return engine.MustFromContext(ctx).SetPedWearingJetpack(id, wearing)
}
func AddClothes(ctx server.Context, id protocol.ElementID, texture, model string, clothesType byte) error {
	return engine.MustFromContext(ctx).AddPedClothes(id, texture, model, clothesType)
}
func ClothesAt(ctx server.Context, id protocol.ElementID, clothesType byte) (server.PedClothes, bool) {
	return engine.MustFromContext(ctx).GetPedClothes(id, clothesType)
}
func RemoveClothes(ctx server.Context, id protocol.ElementID, clothesType byte) error {
	return engine.MustFromContext(ctx).RemovePedClothes(id, clothesType)
}
func AmmoInClip(ctx server.Context, id protocol.ElementID, slot byte) (uint16, bool) {
	return engine.MustFromContext(ctx).GetPedAmmoInClip(id, slot)
}
func Armor(ctx server.Context, id protocol.ElementID) (float32, bool) {
	return engine.MustFromContext(ctx).GetPedArmor(id)
}
func SetArmor(ctx server.Context, id protocol.ElementID, armor float32) error {
	return engine.MustFromContext(ctx).SetPedArmor(id, armor)
}
func FightingStyle(ctx server.Context, id protocol.ElementID) (byte, bool) {
	return engine.MustFromContext(ctx).GetPedFightingStyle(id)
}
func SetFightingStyle(ctx server.Context, id protocol.ElementID, style byte) error {
	return engine.MustFromContext(ctx).SetPedFightingStyle(id, style)
}
func OccupiedVehicle(ctx server.Context, id protocol.ElementID) (protocol.ElementID, bool) {
	return engine.MustFromContext(ctx).GetPedOccupiedVehicle(id)
}
func OccupiedVehicleSeat(ctx server.Context, id protocol.ElementID) (byte, bool) {
	return engine.MustFromContext(ctx).GetPedOccupiedVehicleSeat(id)
}
func Stat(ctx server.Context, id protocol.ElementID, stat byte) (float32, bool) {
	return engine.MustFromContext(ctx).GetPedStat(id, stat)
}
func SetStat(ctx server.Context, id protocol.ElementID, stat byte, value float32) error {
	return engine.MustFromContext(ctx).SetPedStat(id, stat, value)
}
func Target(ctx server.Context, id protocol.ElementID) (protocol.ElementID, bool) {
	return engine.MustFromContext(ctx).GetPedTarget(id)
}
func TotalAmmo(ctx server.Context, id protocol.ElementID, slot byte) (uint16, bool) {
	return engine.MustFromContext(ctx).GetPedTotalAmmo(id, slot)
}
func WalkingStyle(ctx server.Context, id protocol.ElementID) (uint16, bool) {
	return engine.MustFromContext(ctx).GetPedWalkingStyle(id)
}
func SetWalkingStyle(ctx server.Context, id protocol.ElementID, style uint16) error {
	return engine.MustFromContext(ctx).SetPedWalkingStyle(id, style)
}
func Weapon(ctx server.Context, id protocol.ElementID, slot byte) (byte, bool) {
	return engine.MustFromContext(ctx).GetPedWeapon(id, slot)
}
func WeaponSlot(ctx server.Context, id protocol.ElementID) (byte, bool) {
	return engine.MustFromContext(ctx).GetPedWeaponSlot(id)
}
func SetWeaponSlot(ctx server.Context, id protocol.ElementID, slot byte) error {
	return engine.MustFromContext(ctx).SetPedWeaponSlot(id, slot)
}
func ContactElement(ctx server.Context, id protocol.ElementID) (protocol.ElementID, bool) {
	return engine.MustFromContext(ctx).GetPedContactElement(id)
}
func IsChoking(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedChoking(id)
}
func IsDead(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedDead(id)
}
func IsDoingGangDriveby(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedDoingGangDriveby(id)
}
func IsDucked(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedDucked(id)
}
func IsHeadless(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedHeadless(id)
}
func IsInVehicle(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedInVehicle(id)
}
func IsOnGround(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedOnGround(id)
}
func IsReloadingWeapon(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedReloadingWeapon(id)
}
func IsWearingJetpack(ctx server.Context, id protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsPedWearingJetpack(id)
}
func Kill(ctx server.Context, id protocol.ElementID) error {
	return engine.MustFromContext(ctx).KillPed(id)
}
func RemoveFromVehicle(ctx server.Context, id protocol.ElementID) error {
	return engine.MustFromContext(ctx).RemovePedFromVehicle(id)
}
func SetAnimation(ctx server.Context, id protocol.ElementID, animation server.PedAnimation) error {
	return engine.MustFromContext(ctx).SetPedAnimation(id, animation)
}
func SetAnimationProgress(ctx server.Context, id protocol.ElementID, progress float32) error {
	return engine.MustFromContext(ctx).SetPedAnimationProgress(id, progress)
}
func SetAnimationSpeed(ctx server.Context, id protocol.ElementID, speed float32) error {
	return engine.MustFromContext(ctx).SetPedAnimationSpeed(id, speed)
}
func SetDoingGangDriveby(ctx server.Context, id protocol.ElementID, doing bool) error {
	return engine.MustFromContext(ctx).SetPedDoingGangDriveby(id, doing)
}
func SetHeadless(ctx server.Context, id protocol.ElementID, headless bool) error {
	return engine.MustFromContext(ctx).SetPedHeadless(id, headless)
}
func WarpIntoVehicle(ctx server.Context, id, vehicle protocol.ElementID, seat byte) error {
	return engine.MustFromContext(ctx).WarpPedIntoVehicle(id, vehicle, seat)
}
func WarpIntoVehicleFor(ctx server.Context, recipients []transport.ClientID, id, vehicle protocol.ElementID, seat byte) error {
	return engine.MustFromContext(ctx).WarpPedIntoVehicleFor(recipients, id, vehicle, seat)
}
func SetWeapon(ctx server.Context, id protocol.ElementID, slot byte, weapon server.WeaponState) error {
	return engine.MustFromContext(ctx).SetPedWeapon(id, slot, weapon)
}
