package protocol

import (
	"fmt"
	"math"
)

const (
	elementPickup byte = 6

	RPCSetElementHealth byte = 11
	RPCSetPedArmor      byte = 23
	RPCSetPickupType    byte = 103

	PickupTypeHealth byte = 0
	PickupTypeArmor  byte = 1
	PickupTypeWeapon byte = 2
	PickupTypeCustom byte = 3
)

type PickupEntity struct {
	ID        ElementID
	ParentID  ElementID
	Position  Vector3
	Model     uint16
	Interior  byte
	Dimension uint16
	Visible   bool
	Type      byte
	Amount    float32
	Weapon    byte
	Ammo      uint16
}

func EncodePickupEntityAdd(profile Profile, wireVersion uint16, pickup PickupEntity) (OutboundPacket, error) {
	if err := validateWorldEntity(pickup.ID, pickup.ParentID, pickup.Position); err != nil {
		return OutboundPacket{}, err
	}
	if pickup.Type > PickupTypeCustom {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid pickup type %d", pickup.Type)
	}
	if pickup.Model == 0 {
		return OutboundPacket{}, fmt.Errorf("mta protocol: pickup model is required")
	}
	if (pickup.Type == PickupTypeHealth || pickup.Type == PickupTypeArmor) &&
		(math.IsNaN(float64(pickup.Amount)) || math.IsInf(float64(pickup.Amount), 0) || pickup.Amount < 0 || pickup.Amount > 100) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid pickup amount %v", pickup.Amount)
	}
	if pickup.Type == PickupTypeWeapon && (pickup.Weapon >= 64 || pickup.Ammo > 9999) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid pickup weapon or ammo")
	}
	w := &Writer{}
	w.CompressedUint32(1)
	writeEntityHeader(w, profile, wireVersion, pickup.ID, elementPickup, pickup.ParentID, pickup.Interior, pickup.Dimension, true, "")
	writeEntityPosition(w, profile, pickup.Position)
	w.CompressedUint16(pickup.Model)
	w.Bit(pickup.Visible)
	w.Uint32Capped(uint32(pickup.Type), 3)
	switch pickup.Type {
	case PickupTypeArmor:
		writeFloatAsBits(w, pickup.Amount, 8, 0, 127.5)
	case PickupTypeHealth:
		writeFloatAsBits(w, pickup.Amount, 8, 0, 255)
	case PickupTypeWeapon:
		w.Uint32Capped(uint32(pickup.Weapon), 6)
		w.CompressedUint16(pickup.Ammo)
	}
	return OutboundPacket{ID: PacketEntityAdd, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func EncodePickupHideShow(show bool, id ElementID, model uint16) (OutboundPacket, error) {
	w := &Writer{}
	w.Bit(show)
	if id == 0 || id == InvalidElementID || model == 0 {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid pickup hide/show entry")
	}
	if err := w.ElementID(id); err != nil {
		return OutboundPacket{}, err
	}
	w.CompressedUint16(model)
	return OutboundPacket{ID: PacketPickupHideShow, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func EncodePickupHitConfirm(id ElementID, visible, playSound bool) (OutboundPacket, error) {
	w := &Writer{}
	if id == 0 || id == InvalidElementID {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid pickup id")
	}
	if err := w.ElementID(id); err != nil {
		return OutboundPacket{}, err
	}
	w.Bit(visible)
	w.Bit(playSound)
	return OutboundPacket{ID: PacketPickupHitConfirm, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func EncodeSetPickupType(source ElementID, pickupType byte, amount float32, weapon byte, ammo, model uint16) (OutboundPacket, error) {
	p := &Writer{}
	p.Byte(pickupType)
	switch pickupType {
	case PickupTypeHealth, PickupTypeArmor:
		p.Float32(amount)
	case PickupTypeWeapon:
		p.Byte(weapon)
		p.Uint16(ammo)
	case PickupTypeCustom:
		p.Uint16(model)
	default:
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid pickup type %d", pickupType)
	}
	return EncodeElementRPC(RPCSetPickupType, source, p.Bytes())
}

func EncodeSetElementHealth(source ElementID, health float32, timeContext byte) (OutboundPacket, error) {
	p := &Writer{}
	p.Float32(health)
	p.Byte(timeContext)
	return EncodeElementRPC(RPCSetElementHealth, source, p.Bytes())
}

func EncodeSetPedArmor(source ElementID, armor float32, timeContext byte) (OutboundPacket, error) {
	p := &Writer{}
	p.Byte(byte(math.Round(float64(armor * 1.25))))
	p.Byte(timeContext)
	return EncodeElementRPC(RPCSetPedArmor, source, p.Bytes())
}
