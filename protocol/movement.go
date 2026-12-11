package protocol

import (
	"fmt"
	"math"
)

type SyncKeys struct {
	Buttons, Square, Cross byte
	X, Y                   int8
}
type WeaponAim struct {
	Arm       int16
	Origin    Vector3
	Direction Vector3
}

func readSyncKeys(r *Reader, p Profile, version uint16) (k SyncKeys, err error) {
	if k.Buttons, err = r.Byte(); err != nil {
		return
	}
	if p.Codec == CodecNeon202608 || version >= 0x6f {
		for _, p := range []*byte{&k.Square, &k.Cross} {
			var present bool
			present, err = r.Bit()
			if err != nil {
				return
			}
			if present {
				*p, err = r.Byte()
				if err != nil {
					return
				}
			}
		}
	}
	var b byte
	b, err = r.Byte()
	k.X = int8(b)
	if err != nil {
		return
	}
	b, err = r.Byte()
	k.Y = int8(b)
	return
}
func writeSyncKeys(w *Writer, k SyncKeys, p Profile, version uint16) {
	w.Byte(k.Buttons)
	if p.Codec == CodecNeon202608 || version >= 0x6f {
		for _, v := range []byte{k.Square, k.Cross} {
			w.Bit(v != 0 && v != 255)
			if v != 0 && v != 255 {
				w.Byte(v)
			}
		}
	}
	w.Byte(byte(k.X))
	w.Byte(byte(k.Y))
}
func readAim(r *Reader, full bool) (a WeaponAim, err error) {
	var u uint16
	u, err = r.Uint16()
	a.Arm = int16(u)
	if err != nil || !full {
		return
	}
	for _, p := range []*float32{&a.Origin.X, &a.Origin.Y, &a.Origin.Z} {
		*p, err = r.Float32()
		if err != nil {
			return
		}
		if !finitePosition(*p) {
			return a, fmt.Errorf("invalid aim origin")
		}
	}
	// SWeaponAimSync serializes the native norm vector in X,Z,Y order.
	a.Direction, err = readNormVector(r)
	a.Direction.Y, a.Direction.Z = a.Direction.Z, a.Direction.Y
	return
}
func writeAim(w *Writer, a WeaponAim, full bool) {
	w.Uint16(uint16(a.Arm))
	if full {
		w.Float32(a.Origin.X)
		w.Float32(a.Origin.Y)
		w.Float32(a.Origin.Z)
		writeNormVector(w, Vector3{X: a.Direction.X, Y: a.Direction.Z, Z: a.Direction.Y})
	}
}
func syncFlagBits(p Profile, v uint16) int {
	if p.Codec == CodecNeon202608 {
		return 15
	}
	if v >= 0x8a {
		return 13
	}
	return 12
}

// DecodePlayerMovement reads the complete client packet; unlike the historical
// prefix decoder, a truncated tail must never be accepted for replication.
func DecodePlayerMovement(p Profile, v uint16, payload []byte) (out PlayerPureSync, err error) {
	r := NewReader(payload)
	if out.TimeContext, err = r.Byte(); err != nil {
		return
	}
	if out.Keys, err = readSyncKeys(r, p, v); err != nil {
		return
	}
	if p.Codec == CodecNeon202608 {
		if out.Locomotion, err = readByteBits(r, 2); err != nil {
			return
		}
		if out.Locomotion != 0 {
			if out.LocomotionX, err = r.Byte(); err != nil {
				return
			}
			if out.LocomotionY, err = r.Byte(); err != nil {
				return
			}
		}
	}
	var flags uint32
	if p.Codec == CodecNeon202608 {
		flags, err = readUintBits(r, 15)
	} else {
		flags, err = readUintBits(r, 12)
		if err == nil && v >= 0x8a {
			var reload bool
			reload, err = r.Bit()
			if reload {
				flags |= 1 << 12
			}
		}
	}
	if err != nil {
		return
	}
	out.Flags = uint16(flags)
	if flags&(1<<5) != 0 {
		if out.Contact, err = r.ElementID(); err != nil {
			return
		}
	}
	if out.Position, err = readPosition(r, positionBits(p)); err != nil {
		return
	}
	if out.Rotation, err = readFloatAsBits(r, 16, -math.Pi, math.Pi); err != nil {
		return
	}
	if flags&(1<<10) != 0 {
		if out.Velocity, err = readVelocity(r); err != nil {
			return
		}
	}
	if out.Health, err = readFloatAsBits(r, 8, 0, 255); err != nil {
		return
	}
	if out.Armor, err = readFloatAsBits(r, 8, 0, 127.5); err != nil {
		return
	}
	if out.CameraRotation, err = readFloatAsBits(r, 12, -math.Pi, math.Pi); err != nil {
		return
	}
	if err = skipCameraOrientation(r, p); err != nil {
		return
	}
	if flags&(1<<9) != 0 {
		if out.WeaponType, err = r.Byte(); err != nil {
			return
		}
		if out.WeaponSlot, err = readByteBits(r, 4); err != nil {
			return
		}
		if out.WeaponSlot > 12 || out.WeaponType > 46 {
			return out, fmt.Errorf("movement: invalid weapon")
		}
		if slotHasAmmo(out.WeaponSlot) {
			if out.TotalAmmo, err = r.CompressedUint16(); err != nil {
				return
			}
			if out.ClipAmmo, err = r.CompressedUint16(); err != nil {
				return
			}
			if out.Aim, err = readAim(r, out.Keys.Buttons&0x12 != 0); err != nil {
				return
			}
		}
	}
	var damage bool
	if damage, err = r.Bit(); err != nil {
		return
	}
	if damage {
		if _, err = r.ElementID(); err != nil {
			return
		}
		if _, err = readUintBits(r, 9); err != nil {
			return
		}
	}
	err = paddingOnly(r)
	return
}
func paddingOnly(r *Reader) error {
	if r.RemainingBits() > 7 {
		return fmt.Errorf("unexpected trailing sync data")
	}
	for r.RemainingBits() > 0 {
		b, err := r.Bit()
		if err != nil {
			return err
		}
		if b {
			return fmt.Errorf("nonzero sync padding")
		}
	}
	return nil
}
func EncodePlayerMovement(p Profile, v uint16, id ElementID, ping uint16, s PlayerPureSync) (OutboundPacket, error) {
	if id == 0 || id > MaxElementID || !validMotion(s.Position, s.Velocity, s.Aim.Origin, s.Aim.Direction) || !finiteScalars(s.Rotation, s.CameraRotation, s.Health, s.Armor) || s.WeaponSlot > 12 {
		return OutboundPacket{}, fmt.Errorf("movement: invalid state")
	}
	w := &Writer{}
	w.ElementID(id)
	w.Byte(s.TimeContext)
	w.CompressedUint16(ping)
	writeSyncKeys(w, s.Keys, p, v)
	if p.Codec == CodecNeon202608 {
		w.Uint32Capped(uint32(s.Locomotion), 2)
		if s.Locomotion != 0 {
			w.Byte(s.LocomotionX)
			w.Byte(s.LocomotionY)
		}
	}
	if p.Codec == CodecNeon202608 {
		w.Uint32Capped(uint32(s.Flags), 15)
	} else {
		w.Uint32Capped(uint32(s.Flags&0xfff), 12)
		if v >= 0x8a {
			w.Bit(s.Flags&(1<<12) != 0)
		}
	}
	if s.Flags&(1<<5) != 0 {
		if s.Contact == 0 || s.Contact > MaxElementID {
			return OutboundPacket{}, fmt.Errorf("movement: invalid contact")
		}
		w.ElementID(s.Contact)
	}
	writePosition(w, s.Position, positionBits(p))
	writeFloatAsBits(w, wrapRadians(s.Rotation), 16, -math.Pi, math.Pi)
	if s.Flags&(1<<10) != 0 {
		writeVelocity(w, s.Velocity)
	}
	writePositiveFloatAsBits(w, s.Health, 8, 0, 255)
	writePositiveFloatAsBits(w, s.Armor, 8, 0, 127.5)
	writeFloatAsBits(w, wrapRadians(s.CameraRotation), 12, -math.Pi, math.Pi)
	if s.Flags&(1<<9) != 0 {
		w.Uint32Capped(uint32(s.WeaponSlot), 4)
		if slotHasAmmo(s.WeaponSlot) {
			w.CompressedUint16(s.ClipAmmo)
			writeAim(w, s.Aim, s.Keys.Buttons&0x12 != 0)
		}
	}
	return OutboundPacket{ID: PacketPlayerPureSync, Payload: w.Bytes(), Priority: PriorityMedium, Reliability: UnreliableSequenced}, nil
}
func validMotion(vs ...Vector3) bool {
	for _, v := range vs {
		if !finitePosition(v.X) || !finitePosition(v.Y) || !finitePosition(v.Z) {
			return false
		}
	}
	return true
}
func writeVelocity(w *Writer, v Vector3) {
	m := float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y + v.Z*v.Z)))
	w.Bit(m != 0)
	if m == 0 {
		return
	}
	w.Float32(m)
	writeNormVector(w, Vector3{v.X / m, v.Y / m, v.Z / m})
}

// Native RakNet norm vectors store X's sign and optional compressed Y/Z;
// X's magnitude is reconstructed from the unit-length constraint.
func readNormVector(r *Reader) (v Vector3, err error) {
	var negative, zero bool
	if negative, err = r.Bit(); err != nil {
		return
	}
	for _, p := range []*float32{&v.Y, &v.Z} {
		if zero, err = r.Bit(); err != nil {
			return
		}
		if !zero {
			if *p, err = readFloat16(r, -1, 1); err != nil {
				return
			}
		}
	}
	v.X = float32(math.Sqrt(math.Max(0, 1-float64(v.Y*v.Y+v.Z*v.Z))))
	if negative {
		v.X = -v.X
	}
	return
}
func writeNormVector(w *Writer, v Vector3) {
	w.Bit(v.X < 0)
	for _, x := range []float32{v.Y, v.Z} {
		w.Bit(x == 0)
		if x != 0 {
			w.Uint16(uint16((max(float32(-1), min(float32(1), x)) + 1) * 32767.5))
		}
	}
}

type PlayerKeySync struct {
	Keys                     SyncKeys
	Rotation, CameraRotation float32
	Flags                    byte
	WeaponType, WeaponSlot   byte
	ClipAmmo                 uint16
	Aim                      WeaponAim
	Driveby                  byte
	HasWeapon                bool
	Vehicle                  KeySyncVehicle
}

func DecodePlayerKeySync(p Profile, v uint16, payload []byte) (s PlayerKeySync, err error) {
	return DecodePlayerKeySyncWithVehicle(p, v, payload, KeySyncVehicle{})
}

// DecodePlayerKeySyncWithVehicle uses authoritative model/upgrade state: these
// are not carried in keysync, but determine its conditional tail.
func DecodePlayerKeySyncWithVehicle(p Profile, v uint16, payload []byte, vehicle KeySyncVehicle) (s PlayerKeySync, err error) {
	r := NewReader(payload)
	if s.Keys, err = readSyncKeys(r, p, v); err != nil {
		return
	}
	if s.Rotation, err = readFloatAsBits(r, 12, -math.Pi, math.Pi); err != nil {
		return
	}
	if s.CameraRotation, err = readFloatAsBits(r, 12, -math.Pi, math.Pi); err != nil {
		return
	}
	if s.Flags, err = readByteBits(r, 4); err != nil {
		return
	}
	if s.Keys.Buttons&0x12 != 0 {
		var has bool
		if has, err = r.Bit(); err != nil {
			return
		}
		if has {
			s.HasWeapon = true
			if s.WeaponType, err = r.Byte(); err != nil {
				return
			}
			if s.WeaponSlot, err = readByteBits(r, 4); err != nil {
				return
			}
			if s.WeaponSlot > 12 || s.WeaponType > 46 {
				return s, fmt.Errorf("keysync: invalid weapon")
			}
			if slotHasAmmo(s.WeaponSlot) {
				if s.ClipAmmo, err = r.CompressedUint16(); err != nil {
					return
				}
				if s.Aim, err = readAim(r, true); err != nil {
					return
				}
				if s.Driveby, err = r.Byte(); err != nil {
					return
				}
				if s.Driveby > 3 {
					return s, fmt.Errorf("keysync: invalid driveby direction")
				}
			}
		}
	}
	if s.Flags&8 != 0 {
		if s.Vehicle, err = readKeySyncVehicle(r, vehicle); err != nil {
			return
		}
	}
	err = paddingOnly(r)
	return
}
func EncodePlayerKeySync(p Profile, v uint16, id ElementID, s PlayerKeySync) (OutboundPacket, error) {
	if id == 0 || id > MaxElementID || s.WeaponSlot > 12 || s.Driveby > 3 || s.Flags > 15 || !finiteScalars(s.Rotation, s.CameraRotation) || !validMotion(s.Aim.Origin, s.Aim.Direction) {
		return OutboundPacket{}, fmt.Errorf("keysync: invalid state")
	}
	w := &Writer{}
	w.ElementID(id)
	writeSyncKeys(w, s.Keys, p, v)
	writeFloatAsBits(w, wrapRadians(s.Rotation), 12, -math.Pi, math.Pi)
	writeFloatAsBits(w, wrapRadians(s.CameraRotation), 12, -math.Pi, math.Pi)
	w.Uint32Capped(uint32(s.Flags), 4)
	if s.Keys.Buttons&0x12 != 0 {
		w.Uint32Capped(uint32(s.WeaponSlot), 4)
		if slotHasAmmo(s.WeaponSlot) {
			w.CompressedUint16(s.ClipAmmo)
			writeAim(w, s.Aim, true)
			w.Byte(s.Driveby)
		}
	}
	if s.Flags&8 != 0 {
		if err := writeKeySyncVehicle(w, s.Vehicle); err != nil {
			return OutboundPacket{}, err
		}
	}
	return OutboundPacket{ID: PacketPlayerKeySync, Payload: w.Bytes(), Priority: PriorityMedium, Reliability: UnreliableSequenced}, nil
}

// EncodeVehicleMovement writes the supported car/passenger subset. The source
// seat is obtained from the already replicated player occupancy on the client.
func EncodeVehicleMovement(p Profile, v uint16, id ElementID, ping uint16, s PlayerVehiclePureSync) (OutboundPacket, error) {
	if id == 0 || id > MaxElementID || s.RemoteModel < 0 || s.RemoteModel > 65535 || !IsSupportedVehicleModel(uint16(s.RemoteModel)) || s.Seat > 3 || !finiteScalars(s.VehicleHealth, s.PlayerHealth, s.PlayerArmor) || !validMotion(s.Position, s.Rotation, s.Velocity, s.TurnVelocity, s.Aim.Origin, s.Aim.Direction) || s.WeaponSlot > 12 {
		return OutboundPacket{}, fmt.Errorf("vehicle movement: invalid state")
	}
	if s.RemoteModel == 425 {
		if s.Seat != 0 {
			return OutboundPacket{}, fmt.Errorf("vehicle movement: Hunter has no passengers")
		}
		s.Flags |= 1 << 8
	} else if s.Flags&(1<<8) != 0 || s.AircraftLeft || s.AircraftRight {
		return OutboundPacket{}, fmt.Errorf("vehicle movement: aircraft state on non-aircraft")
	}
	w := &Writer{}
	w.ElementID(id)
	w.Byte(s.TimeContext)
	w.CompressedUint16(ping)
	writeSyncKeys(w, s.Keys, p, v)
	if p.Codec == CodecNeon202608 || v >= 0x5f {
		w.Int32(s.RemoteModel)
	}
	if s.Seat == 0 {
		writePosition(w, s.Position, positionBits(p))
		writeRotationDegrees(w, s.Rotation)
		writeVelocity(w, s.Velocity)
		writeVelocity(w, s.TurnVelocity)
		writePositiveFloatAsBits(w, s.VehicleHealth, 12, 0, 2047.5)
		if p.Codec == CodecNeon202608 || v >= 0x42 {
			w.Bit(false)
		}
	}
	writePositiveFloatAsBits(w, s.PlayerHealth, 8, 0, 255)
	writePositiveFloatAsBits(w, s.PlayerArmor, 8, 0, 127.5)
	w.Uint32Capped(uint32(s.Flags), 11)
	if s.Flags&(1<<9) != 0 {
		w.Uint32Capped(uint32(s.WeaponSlot), 4)
		if s.Flags&2 != 0 && slotHasAmmo(s.WeaponSlot) {
			if p.Codec == CodecNeon202608 || v >= 0x44 {
				w.CompressedUint16(s.TotalAmmo)
			}
			w.CompressedUint16(s.ClipAmmo)
			writeAim(w, s.Aim, true)
			w.Uint32Capped(uint32(s.Driveby), 2)
		}
	}
	if s.Seat == 0 && vehicleModelHasDoors(uint16(s.RemoteModel)) {
		for _, ratio := range s.DoorRatios {
			writeDoorRatio(w, ratio)
		}
	}
	if s.RemoteModel == 425 {
		w.Bit(s.AircraftLeft)
		w.Bit(s.AircraftRight)
	}
	if p.Codec == CodecNeon202608 || v >= 0x5d {
		w.Uint32Capped(0, 4)
	} // damage is sent by VEHICLE_DAMAGESYNC
	if p.Codec == CodecNeon202608 || v >= 0x87 {
		w.Bit(s.OnFire)
	}
	return OutboundPacket{ID: PacketPlayerVehiclePureSync, Payload: w.Bytes(), Priority: PriorityMedium, Reliability: UnreliableSequenced}, nil
}

func finiteScalars(values ...float32) bool {
	for _, v := range values {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return false
		}
	}
	return true
}
