package protocol

import "fmt"

type ExplosionType byte

const (
	ExplosionGrenade ExplosionType = iota
	ExplosionMolotov
	ExplosionRocket
	ExplosionRocketWeak
	ExplosionCar
	ExplosionCarQuick
	ExplosionBoat
	ExplosionHeli
	ExplosionMine
	ExplosionObject
	ExplosionTankGrenade
	ExplosionSmall
	ExplosionTiny
)

type Explosion struct {
	Position                    Vector3
	Type                        ExplosionType
	SourceElement               ElementID
	OriginElement               ElementID
	VehicleResponsible          bool
	BlowVehicleWithoutExplosion bool
}

// EncodeExplosionSync implements CExplosionSyncPacket::Write for server-origin
// explosions. Source latency is only encoded when SourceElement is set.
func EncodeExplosionSync(profile Profile, explosion Explosion) (OutboundPacket, error) {
	if explosion.Type > ExplosionTiny {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid explosion type %d", explosion.Type)
	}
	if !finitePosition(explosion.Position.X) || !finitePosition(explosion.Position.Y) || !finitePosition(explosion.Position.Z) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid explosion position")
	}
	w := &Writer{}
	if explosion.SourceElement != 0 && explosion.SourceElement != InvalidElementID {
		w.Bit(true)
		if err := w.ElementID(explosion.SourceElement); err != nil {
			return OutboundPacket{}, err
		}
		w.CompressedUint16(0)
	} else {
		w.Bit(false)
	}
	if explosion.OriginElement != 0 && explosion.OriginElement != InvalidElementID {
		w.Bit(true)
		if err := w.ElementID(explosion.OriginElement); err != nil {
			return OutboundPacket{}, err
		}
		w.Bit(explosion.VehicleResponsible)
		if explosion.VehicleResponsible {
			w.Bit(explosion.BlowVehicleWithoutExplosion)
		}
	} else {
		w.Bit(false)
	}
	positionBits := 24
	if profile.Codec == CodecNeon202608 {
		positionBits = 25
	}
	writeFixedPositionComponent(w, explosion.Position.X, positionBits)
	writeFixedPositionComponent(w, explosion.Position.Y, positionBits)
	w.Float32(explosion.Position.Z)
	w.Uint32Capped(uint32(explosion.Type), 4)
	return OutboundPacket{ID: PacketExplosion, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func BodyPartName(id byte) (string, bool) {
	switch id {
	case 3:
		return "Torso", true
	case 4:
		return "Ass", true
	case 5:
		return "Left Arm", true
	case 6:
		return "Right Arm", true
	case 7:
		return "Left Leg", true
	case 8:
		return "Right Leg", true
	case 9:
		return "Head", true
	default:
		return "", false
	}
}
