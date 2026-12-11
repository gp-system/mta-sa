package protocol

import "fmt"

const RPCGiveWeapon byte = 73

func EncodeElementRPC(action byte, source ElementID, payload []byte) (OutboundPacket, error) {
	w := &Writer{}
	w.Byte(action)
	if err := w.ElementID(source); err != nil {
		return OutboundPacket{}, err
	}
	w.Raw(payload)
	return OutboundPacket{ID: PacketLuaElementRPC, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func EncodeGiveWeapon(source ElementID, weaponType byte, ammo uint16, setAsCurrent bool) (OutboundPacket, error) {
	if weaponType >= 64 {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid weapon type %d", weaponType)
	}
	payload := &Writer{}
	payload.Uint32Capped(uint32(weaponType), 6)
	payload.CompressedUint16(ammo)
	payload.Bit(setAsCurrent)
	return EncodeElementRPC(RPCGiveWeapon, source, payload.Bytes())
}
