package protocol

import "fmt"

type PlayerWasted struct {
	AnimationGroup uint32
	AnimationID    uint32
	Killer         ElementID
	Weapon         byte
	BodyPart       byte
	Position       Vector3
	Ammo           uint16
}

// DecodePlayerWasted implements the client-to-server half of
// CPlayerWastedPacket. Neon uses its extended 25-bit world coordinates.
func DecodePlayerWasted(profile Profile, payload []byte) (PlayerWasted, error) {
	r := NewReader(payload)
	var result PlayerWasted
	var err error
	if result.AnimationGroup, err = r.CompressedUint32(); err != nil {
		return result, fmt.Errorf("wasted animation group: %w", err)
	}
	if result.AnimationID, err = r.CompressedUint32(); err != nil {
		return result, fmt.Errorf("wasted animation ID: %w", err)
	}
	if result.Killer, err = r.ElementID(); err != nil {
		return result, fmt.Errorf("wasted killer: %w", err)
	}
	weapon, err := r.CappedLE(6)
	if err != nil {
		return result, fmt.Errorf("wasted weapon: %w", err)
	}
	result.Weapon = weapon[0] & 0x3f
	bodyPart, err := r.CappedLE(3)
	if err != nil {
		return result, fmt.Errorf("wasted body part: %w", err)
	}
	result.BodyPart = (bodyPart[0] & 7) + 3
	componentBits := 24
	if profile.Codec == CodecNeon202608 {
		componentBits = 25
	}
	if result.Position.X, err = readFixedPositionComponent(r, componentBits); err != nil {
		return result, fmt.Errorf("wasted X: %w", err)
	}
	if result.Position.Y, err = readFixedPositionComponent(r, componentBits); err != nil {
		return result, fmt.Errorf("wasted Y: %w", err)
	}
	if result.Position.Z, err = r.Float32(); err != nil {
		return result, fmt.Errorf("wasted Z: %w", err)
	}
	if !finitePosition(result.Position.X) || !finitePosition(result.Position.Y) || !finitePosition(result.Position.Z) {
		return result, fmt.Errorf("wasted position is outside protocol limits: %v, %v, %v", result.Position.X, result.Position.Y, result.Position.Z)
	}
	if result.Ammo, err = r.CompressedUint16(); err != nil {
		return result, fmt.Errorf("wasted ammo: %w", err)
	}
	return result, nil
}
