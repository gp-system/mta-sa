package protocol

import (
	"fmt"
	"math"
)

const (
	elementObject byte = 3
	elementMarker byte = 4

	RPCWarpPedIntoVehicle byte = 34
)

type ObjectEntity struct {
	ID                ElementID
	ParentID          ElementID
	Model             uint16
	Position          Vector3
	RotationDegrees   Vector3
	Scale             Vector3
	Interior          byte
	Dimension         uint16
	Alpha             byte
	CollisionsEnabled bool
	DoubleSided       bool
	Breakable         bool
	Health            float32
}

type MarkerEntity struct {
	ID        ElementID
	ParentID  ElementID
	Type      string
	Position  Vector3
	Size      float32
	Red       byte
	Green     byte
	Blue      byte
	Alpha     byte
	Interior  byte
	Dimension uint16
}

func EncodeObjectEntityAdd(profile Profile, wireVersion uint16, object ObjectEntity) (OutboundPacket, error) {
	return EncodeObjectEntitiesAdd(profile, wireVersion, []ObjectEntity{object})
}

func EncodeObjectEntitiesAdd(profile Profile, wireVersion uint16, objects []ObjectEntity) (OutboundPacket, error) {
	w := &Writer{}
	w.CompressedUint32(uint32(len(objects)))
	for _, object := range objects {
		if err := validateWorldEntity(object.ID, object.ParentID, object.Position); err != nil {
			return OutboundPacket{}, err
		}
		writeEntityHeader(w, profile, wireVersion, object.ID, elementObject, object.ParentID, object.Interior, object.Dimension, object.CollisionsEnabled, "")
		writeEntityPosition(w, profile, object.Position)
		w.Uint16(rotationRadians(object.RotationDegrees.X))
		w.Uint16(rotationRadians(object.RotationDegrees.Y))
		w.Uint16(rotationRadians(object.RotationDegrees.Z))
		w.CompressedUint16(object.Model)
		w.CompressedByte(255 - object.Alpha)
		w.Bit(false) // not low LOD
		if err := w.ElementID(InvalidElementID); err != nil {
			return OutboundPacket{}, err
		}
		w.Bit(object.DoubleSided)
		w.Bit(object.Breakable)
		w.Bit(false) // not visible in all dimensions
		w.Bit(false) // no move animation
		writeObjectScale(w, object.Scale)
		w.Bit(false) // not frozen
		health := object.Health
		if health == 0 {
			health = 1000
		}
		writeFloatAsBits(w, health, 11, 0, 1023.5)
		w.Bit(health <= 0)
		w.Bit(false) // not respawnable
	}
	return OutboundPacket{ID: PacketEntityAdd, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func EncodeMarkerEntityAdd(profile Profile, wireVersion uint16, marker MarkerEntity) (OutboundPacket, error) {
	return EncodeMarkerEntitiesAdd(profile, wireVersion, []MarkerEntity{marker})
}

func EncodeMarkerEntitiesAdd(profile Profile, wireVersion uint16, markers []MarkerEntity) (OutboundPacket, error) {
	w := &Writer{}
	w.CompressedUint32(uint32(len(markers)))
	for _, marker := range markers {
		if err := validateWorldEntity(marker.ID, marker.ParentID, marker.Position); err != nil {
			return OutboundPacket{}, err
		}
		writeEntityHeader(w, profile, wireVersion, marker.ID, elementMarker, marker.ParentID, marker.Interior, marker.Dimension, true, "")
		writeEntityPosition(w, profile, marker.Position)
		markerType, err := markerTypeID(marker.Type)
		if err != nil {
			return OutboundPacket{}, err
		}
		w.Uint32Capped(uint32(markerType), 3)
		size := marker.Size
		if size <= 0 {
			size = 4
		}
		w.Float32(size)
		w.Byte(marker.Red)
		w.Byte(marker.Green)
		w.Byte(marker.Blue)
		w.Byte(marker.Alpha)
		if markerType == 0 || markerType == 1 {
			w.Bit(false) // no checkpoint/ring target yet
		}
		w.Bit(false) // do not ignore marker alpha limits
	}
	return OutboundPacket{ID: PacketEntityAdd, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func EncodeWarpPedIntoVehicle(source, vehicle ElementID, seat, timeContext byte) (OutboundPacket, error) {
	payload := &Writer{}
	if err := payload.ElementID(vehicle); err != nil {
		return OutboundPacket{}, err
	}
	payload.Byte(seat)
	payload.Byte(timeContext)
	return EncodeElementRPC(RPCWarpPedIntoVehicle, source, payload.Bytes())
}

func writeEntityHeader(w *Writer, profile Profile, wireVersion uint16, id ElementID, entityType byte, parent ElementID, interior byte, dimension uint16, collisions bool, name string) {
	_ = w.ElementID(id)
	w.Byte(entityType)
	_ = w.ElementID(parent)
	w.Byte(interior)
	w.CompressedUint16(dimension)
	w.Bit(false) // not attached
	w.Bit(collisions)
	if profile.Codec == CodecNeon202608 || wireVersion >= 0x56 {
		w.Bit(true)
	}
	w.CompressedUint16(0)
	w.CompressedUint16(uint16(len(name)))
	w.Raw([]byte(name))
	w.Byte(1)
}

func writeEntityPosition(w *Writer, profile Profile, position Vector3) {
	positionBits := 24
	if profile.Codec == CodecNeon202608 {
		positionBits = 25
	}
	writeFixedPositionComponent(w, position.X, positionBits)
	writeFixedPositionComponent(w, position.Y, positionBits)
	w.Float32(position.Z)
}

func writeObjectScale(w *Writer, scale Vector3) {
	if scale.X == 0 && scale.Y == 0 && scale.Z == 0 {
		scale = Vector3{X: 1, Y: 1, Z: 1}
	}
	uniform := scale.X == scale.Y && scale.X == scale.Z
	w.Bit(uniform)
	if uniform {
		unit := scale.X == 1
		w.Bit(unit)
		if !unit {
			w.Float32(scale.X)
		}
		return
	}
	w.Float32(scale.X)
	w.Float32(scale.Y)
	w.Float32(scale.Z)
}

func validateWorldEntity(id, parent ElementID, position Vector3) error {
	if id == 0 || id == InvalidElementID {
		return fmt.Errorf("mta protocol: entity id is required")
	}
	if parent == 0 || parent == InvalidElementID {
		return fmt.Errorf("mta protocol: entity parent is required")
	}
	if !finitePosition(position.X) || !finitePosition(position.Y) || !finitePosition(position.Z) {
		return fmt.Errorf("mta protocol: invalid entity position")
	}
	return nil
}

// IsSupportedObjectModel is the generated CObjectManager bit table from the
// pinned MTA 1.6 source. Keeping the exact sparse set also rejects ped,
// vehicle, upgrade and nonexistent IDs that merely fall below 20001.
func IsSupportedObjectModel(model uint16) bool {
	if model >= 20001 {
		return false
	}
	const table = "02000000000000000000000000000000000000000000000000000000000000000000000000f0ffffffedefffffff3f00ff3e000000000000000000000000000000000000000000000000000080ffffffffff3fe1fffffff7ffffffffffffffffffffff01ffffffffffffffffffffffffffc7ffffffffffffffffffff7fffffffffffffffffffff3fffffffffffffffffffffffffff0380ffffffffffffffffffffffffffffffffffffffffffbffd0f80fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe7ffffffffffffffffffffffffffffffffffffffffffffffffffffffffbfffffffffffffff07080200402000005eb6fffbffffffffffffffffffcffffffffffffffffffedfffffffffffffffffffffffffffffff7dfffffffffffff3ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff3ffff7fdffffffffffffffffffbfffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff3fc0ffffffffffffffffffffffffffffffffffffffffffffffffffff0700000000c0ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffdf0300feffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00c0ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff070080ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff070000f8ffffffffffffffffffffffffffffffffffffffffffffffffffffbf030000ffffffffffffffffefffffffffffffffffffffffffffffffffffffffffff3f000000000000000000000000000000000000000000000000000000000000000000000000000000000080ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff010080ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff3ffcffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff03e0ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7ffcffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7ff8ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffc1fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff3ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0300000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0f0000c0ffffffffffffffffff0fffffffffffffffffffffffffffffffffffffffffffffffffffffff0700000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000080fffffffffffffffffffffffffffffffffffffdffffd7ffffffffffffffffffff0ffcf3fffffffff8ffffff81ffffff3ffcfffffffffffffffffffffdffffeffff7000000000000000000000000000000feffffffff010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff070000f0ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f050000ffffffffdfffffffffffffff7f230100000000000000000000ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
	chunk := int(model) / 32
	shift := uint(model) % 32
	offset := chunk * 8
	var word uint32
	for index := 0; index < 8; index++ {
		word |= uint32(hexNibble(table[offset+index])) << uint(index*4)
	}
	return word&(1<<shift) != 0
}

func hexNibble(value byte) byte {
	if value >= '0' && value <= '9' {
		return value - '0'
	}
	return value - 'a' + 10
}

func rotationRadians(degrees float32) uint16 {
	radians := math.Mod(float64(degrees)*(math.Pi/180), 2*math.Pi)
	if radians < 0 {
		radians += 2 * math.Pi
	}
	return uint16(radians * (65536 / (2 * math.Pi)))
}

func markerTypeID(value string) (byte, error) {
	switch value {
	case "", "checkpoint":
		return 0, nil
	case "ring":
		return 1, nil
	case "cylinder":
		return 2, nil
	case "arrow":
		return 3, nil
	case "corona":
		return 4, nil
	default:
		return 0, fmt.Errorf("mta protocol: unsupported marker type %q", value)
	}
}
