package protocol

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Vector3 is a position in GTA world coordinates.
type Vector3 struct {
	X float32
	Y float32
	Z float32
}

// PlayerPureSync contains the part of PLAYER_PURESYNC the core needs in order
// to maintain the authoritative player position and acknowledge movement.
type PlayerPureSync struct {
	Keys                                 SyncKeys
	Flags                                uint16
	Contact                              ElementID
	Velocity                             Vector3
	Health, Armor, CameraRotation        float32
	Locomotion, LocomotionX, LocomotionY byte
	WeaponType, WeaponSlot               byte
	TotalAmmo, ClipAmmo                  uint16
	Aim                                  WeaponAim
	TimeContext                          byte
	Position                             Vector3
	Rotation                             float32
}

// DecodePlayerPureSync decodes the prefix shared by the complete puresync
// packet. MTANeon has an extra native-task locomotion field and uses 25-bit
// extended-world X/Y coordinates; MTA 1.6 uses the legacy 24-bit coordinates.
func DecodePlayerPureSync(profile Profile, wireVersion uint16, payload []byte) (PlayerPureSync, error) {
	r := NewReader(payload)
	context, err := r.Byte()
	if err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync time context: %w", err)
	}

	if _, err = readSyncKeys(r, profile, wireVersion); err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync keys: %w", err)
	}

	if profile.Codec == CodecNeon202608 {
		modeData, readErr := r.CappedLE(2)
		if readErr != nil {
			return PlayerPureSync{}, fmt.Errorf("puresync native locomotion: %w", readErr)
		}
		if modeData[0]&3 != 0 {
			if _, readErr = r.Raw(2); readErr != nil {
				return PlayerPureSync{}, fmt.Errorf("puresync native locomotion sticks: %w", readErr)
			}
		}
	}

	// MTA 1.6's pinned release writes its original 12 flags and adds the reload
	// bit only from eBitStreamVersion::IsPedReloadingWeapon (0x8a). Neon has a
	// new incompatible netcode epoch and always writes its complete 15-bit set.
	flagBits := 12
	if profile.Codec == CodecNeon202608 {
		flagBits = 15
	}
	flags, err := r.CappedLE(flagBits)
	if err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync flags: %w", err)
	}
	if profile.Codec == CodecMTA16 && wireVersion >= 0x8a {
		if _, err = r.Bit(); err != nil {
			return PlayerPureSync{}, err
		}
	}
	const hasContactMask = 1 << 5
	if flags[0]&hasContactMask != 0 {
		if _, err = r.ElementID(); err != nil {
			return PlayerPureSync{}, fmt.Errorf("puresync contact element: %w", err)
		}
	}

	componentBits := 24
	if profile.Codec == CodecNeon202608 {
		componentBits = 25
	}
	x, err := readFixedPositionComponent(r, componentBits)
	if err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync X: %w", err)
	}
	y, err := readFixedPositionComponent(r, componentBits)
	if err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync Y: %w", err)
	}
	z, err := r.Float32()
	if err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync Z: %w", err)
	}
	if !finitePosition(x) || !finitePosition(y) || !finitePosition(z) {
		return PlayerPureSync{}, fmt.Errorf("puresync position is outside protocol limits: %v, %v, %v", x, y, z)
	}
	rotation, err := readFloatAsBits(r, 16, -math.Pi, math.Pi)
	if err != nil {
		return PlayerPureSync{}, fmt.Errorf("puresync rotation: %w", err)
	}
	return PlayerPureSync{TimeContext: context, Position: Vector3{X: x, Y: y, Z: z}, Rotation: rotation}, nil
}

// EncodeReturnSyncOnFoot creates the acknowledgement consumed by CNetAPI's
// network-trouble watchdog. The native server sends this every fourth accepted
// PLAYER_PURESYNC packet with high priority and RELIABLE delivery.
func EncodeReturnSyncOnFoot(profile Profile, position Vector3) (OutboundPacket, error) {
	if !finitePosition(position.X) || !finitePosition(position.Y) || !finitePosition(position.Z) {
		return OutboundPacket{}, fmt.Errorf("return sync position is outside protocol limits: %v, %v, %v", position.X, position.Y, position.Z)
	}
	w := &Writer{}
	w.Bit(false) // player is not in a vehicle
	componentBits := 24
	if profile.Codec == CodecNeon202608 {
		componentBits = 25
	}
	writeFixedPositionComponent(w, position.X, componentBits)
	writeFixedPositionComponent(w, position.Y, componentBits)
	w.Float32(position.Z)
	return OutboundPacket{
		ID:          PacketReturnSync,
		Payload:     w.Bytes(),
		Priority:    PriorityHigh,
		Reliability: Reliable,
	}, nil
}

func readFixedPositionComponent(r *Reader, bits int) (float32, error) {
	data, err := r.CappedLE(bits)
	if err != nil {
		return 0, err
	}
	var padded [4]byte
	copy(padded[:], data)
	raw := binary.LittleEndian.Uint32(padded[:])
	if raw&(uint32(1)<<uint(bits-1)) != 0 {
		raw |= ^uint32(0) << uint(bits)
	}
	return float32(int32(raw)) / 1024, nil
}

func writeFixedPositionComponent(w *Writer, value float32, bits int) {
	integerBits := bits - 10
	minimum := -float64(uint64(1) << uint(integerBits-1))
	maximum := float64((uint64(1) << uint(integerBits-1)) - 1)
	clamped := math.Max(minimum, math.Min(maximum, float64(value)))
	// MTA's Round helper rounds halves away from zero.
	scaled := math.Round(clamped * 1024)
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], uint32(int32(scaled)))
	w.CappedLE(data[:], bits)
}

func readFloatAsBits(r *Reader, bits int, minimum, maximum float32) (float32, error) {
	data, err := r.CappedLE(bits)
	if err != nil {
		return 0, err
	}
	var padded [4]byte
	copy(padded[:], data)
	raw := binary.LittleEndian.Uint32(padded[:])
	maximumRaw := float32((uint32(1) << uint(bits)) - 1)
	alpha := float32(raw) / maximumRaw
	return minimum + alpha*(maximum-minimum), nil
}

func writeFloatAsBits(w *Writer, value float32, bits int, minimum, maximum float32) {
	alpha := (float64(value) - float64(minimum)) / (float64(maximum) - float64(minimum))
	alpha = math.Max(0, math.Min(1, alpha))
	raw := uint32(math.Round(float64((uint32(1)<<uint(bits))-1) * alpha))
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], raw)
	w.CappedLE(data[:], bits)
}

func finitePosition(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0) && value > -100000 && value < 100000
}

// Health codecs preserve a positive value even below half a quantization step.
func writePositiveFloatAsBits(w *Writer, value float32, bits int, minimum, maximum float32) {
	if value > minimum {
		value = max(value, minimum+(maximum-minimum)/float32((uint32(1)<<uint(bits))-1))
	}
	writeFloatAsBits(w, value, bits, minimum, maximum)
}
func wrapRadians(value float32) float32 {
	return float32(math.Remainder(float64(value), 2*math.Pi))
}
