package protocol

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// PlayerEntity is the supported PLAYER_LIST state. See docs/roadmap/group-core.md
// for the pinned writer/reader audit and the native AC/SD prefix boundary.
type PlayerEntity struct {
	ID                      ElementID
	Name                    string
	TimeContext             byte
	BitStreamVersion        uint16
	Model                   uint16
	Position                Vector3
	Rotation                float32
	Dimension               uint16
	Interior                byte
	Dead, Jetpack, Headless bool
	Vehicle                 ElementID
	Seat                    byte
	FightingStyle           byte
	Weapons                 [16]byte
}

func EncodePlayerList(profile Profile, version uint16, p PlayerEntity) (OutboundPacket, error) {
	if p.ID == 0 || p.ID > MaxElementID || len(p.Name) < 1 || len(p.Name) > 22 || !utf8.ValidString(p.Name) || strings.IndexByte(p.Name, 0) >= 0 || p.Model > 312 || p.Model == 74 || p.Model == 149 || p.Model == 208 || p.Seat > 7 {
		return OutboundPacket{}, fmt.Errorf("player list: invalid player")
	}
	if !finitePosition(p.Position.X) || !finitePosition(p.Position.Y) || !finitePosition(p.Position.Z) || math.IsNaN(float64(p.Rotation)) || math.IsInf(float64(p.Rotation), 0) {
		return OutboundPacket{}, fmt.Errorf("player list: invalid position or rotation")
	}
	w := &Writer{}
	w.Bit(false)
	w.ElementID(p.ID)
	w.Byte(p.TimeContext)
	w.Byte(byte(len(p.Name)))
	w.Raw([]byte(p.Name))
	if profile.Codec == CodecNeon202608 || version >= 0x34 {
		w.Uint16(p.BitStreamVersion)
		w.Uint32(0)
	}
	inVehicle := p.Vehicle != 0 && p.Vehicle != InvalidElementID
	w.Bit(p.Dead)
	w.Bit(true)
	w.Bit(inVehicle)
	w.Bit(p.Jetpack)
	w.Bit(true)
	w.Bit(false)
	w.Bit(p.Headless)
	w.Bit(false)
	w.Byte(0) // default nametag
	if profile.Codec == CodecNeon202608 || version > 0x4b {
		w.Byte(0)
	}
	w.CompressedUint16(p.Model)
	w.Bit(false) // no replicated team
	if inVehicle {
		if p.Vehicle > MaxElementID {
			return OutboundPacket{}, fmt.Errorf("player list: invalid vehicle")
		}
		w.ElementID(p.Vehicle)
		w.Uint32Capped(uint32(p.Seat), 4)
	} else {
		writePosition(w, p.Position, positionBits(profile))
		writeFloatAsBits(w, wrapRadians(p.Rotation), 16, -math.Pi, math.Pi)
	}
	w.CompressedUint16(p.Dimension)
	w.Byte(p.FightingStyle)
	w.CompressedByte(0)
	w.Byte(p.Interior)
	for _, weapon := range p.Weapons {
		if weapon > 63 {
			return OutboundPacket{}, fmt.Errorf("player list: invalid weapon")
		}
		w.Bit(weapon != 0)
		if weapon != 0 {
			w.Uint32Capped(uint32(weapon), 6)
		}
	}
	if profile.Codec == CodecNeon202608 {
		w.Bit(false)
	} // no animation task
	return OutboundPacket{ID: PacketPlayerList, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}
func EncodePlayerRemove(id ElementID) (OutboundPacket, error) {
	return EncodePlayerQuit(id, false)
}
func EncodePlayerQuit(id ElementID, kicked bool) (OutboundPacket, error) {
	if id == 0 || id > MaxElementID {
		return OutboundPacket{}, fmt.Errorf("player quit: invalid ID")
	}
	w := &Writer{}
	w.ElementID(id)
	if kicked {
		w.Uint32Capped(1, 3)
	} else {
		w.Uint32Capped(0, 3)
	}
	return OutboundPacket{ID: PacketPlayerQuit, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}
func EncodePlayerWasted(id ElementID, context byte, p PlayerWasted) (OutboundPacket, error) {
	if id == 0 || id > MaxElementID || p.Weapon > 63 || p.BodyPart < 3 || p.BodyPart > 9 {
		return OutboundPacket{}, fmt.Errorf("player wasted: invalid fields")
	}
	w := &Writer{}
	w.ElementID(id)
	w.ElementID(p.Killer)
	w.Uint32Capped(uint32(p.Weapon), 6)
	w.Uint32Capped(uint32(p.BodyPart-3), 3)
	w.Bit(false)
	w.Byte(context)
	w.CompressedUint32(p.AnimationGroup)
	w.CompressedUint32(p.AnimationID)
	return OutboundPacket{ID: PacketPlayerWasted, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}
func positionBits(p Profile) int {
	if p.Codec == CodecNeon202608 {
		return 25
	}
	return 24
}

func EncodePlayerKick(responsible, reason string) (OutboundPacket, error) {
	if len(responsible) > 30 {
		responsible = responsible[:27] + "..."
	}
	if len(reason) > 128 {
		reason = reason[:125] + "..."
	}
	message := responsible
	if reason != "" {
		message += " (" + reason + ")"
	}
	w := &Writer{}
	w.Uint32Capped(19, 5) // CPlayerDisconnectedPacket::KICK
	if message != "" {
		if err := w.String(message); err != nil {
			return OutboundPacket{}, err
		}
	}
	return OutboundPacket{ID: PacketServerDisconnected, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}
