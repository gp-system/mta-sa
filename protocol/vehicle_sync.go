package protocol

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	VehicleRequestIn       byte = 0
	VehicleNotifyIn        byte = 1
	VehicleNotifyInAbort   byte = 2
	VehicleRequestOut      byte = 3
	VehicleNotifyOut       byte = 4
	VehicleNotifyOutAbort  byte = 5
	VehicleNotifyJack      byte = 6
	VehicleNotifyJackAbort byte = 7
	VehicleNotifyFellOff   byte = 8
)

const (
	VehicleRequestInConfirmed      byte = 0
	VehicleNotifyInReturn          byte = 1
	VehicleNotifyInAbortReturn     byte = 2
	VehicleRequestOutConfirmed     byte = 3
	VehicleNotifyOutReturn         byte = 4
	VehicleNotifyOutAbortReturn    byte = 5
	VehicleNotifyFellOffReturn     byte = 6
	VehicleRequestJackConfirmed    byte = 7
	VehicleNotifyJackReturn        byte = 8
	VehicleAttemptFailed           byte = 9
	VehicleAttemptFailInvalid      byte = 0
	VehicleAttemptFailScript       byte = 1
	VehicleAttemptFailScriptSecond byte = 2
	VehicleAttemptFailJackedAction byte = 3
	VehicleAttemptFailSeat         byte = 4
	VehicleAttemptFailDistance     byte = 5
	VehicleAttemptFailInVehicle    byte = 6
	VehicleAttemptFailAction       byte = 7
	VehicleAttemptFailTrailer      byte = 8
)

type VehicleInOut struct {
	PedID          ElementID
	VehicleID      ElementID
	Action         byte
	Seat           byte
	Door           byte
	OnWater        bool
	DoorRatio      float32
	StartedJacking bool
}

type VehicleInOutReply struct {
	PedID           ElementID
	VehicleID       ElementID
	Seat            byte
	Action          byte
	Door            byte
	FailReason      byte
	CorrectPosition *Vector3
	DoorRatio       float32
	PedIn           ElementID
	PedOut          ElementID
}

type VehicleDamage struct {
	DoorChanged  [6]bool
	WheelChanged [4]bool
	PanelChanged [7]bool
	LightChanged [4]bool
	Doors        [6]byte
	Wheels       [4]byte
	Panels       [7]byte
	Lights       [4]byte
}

type VehicleDamageSync struct {
	VehicleID ElementID
	Damage    VehicleDamage
}

type PlayerVehiclePureSync struct {
	AircraftLeft, AircraftRight bool
	Keys                        SyncKeys
	Flags                       uint16
	WeaponSlot                  byte
	TotalAmmo, ClipAmmo         uint16
	Aim                         WeaponAim
	Driveby                     byte
	DoorRatios                  [4]float32
	TimeContext                 byte
	RemoteModel                 int32
	Position                    Vector3
	Seat                        byte
	Rotation                    Vector3
	Velocity                    Vector3
	TurnVelocity                Vector3
	VehicleHealth               float32
	PlayerHealth                float32
	PlayerArmor                 float32
	OnFire                      bool
}

func DecodeVehicleInOut(payload []byte) (VehicleInOut, error) {
	r := NewReader(payload)
	var result VehicleInOut
	var err error
	if result.PedID, err = r.ElementID(); err != nil {
		return result, fmt.Errorf("vehicle in/out ped: %w", err)
	}
	if result.VehicleID, err = r.ElementID(); err != nil {
		return result, fmt.Errorf("vehicle in/out vehicle: %w", err)
	}
	if result.Action, err = readByteBits(r, 4); err != nil {
		return result, fmt.Errorf("vehicle in/out action: %w", err)
	}
	switch result.Action {
	case VehicleRequestIn:
		if result.Seat, err = readByteBits(r, 4); err != nil {
			return result, fmt.Errorf("vehicle in/out seat: %w", err)
		}
		if result.OnWater, err = r.Bit(); err != nil {
			return result, fmt.Errorf("vehicle in/out water: %w", err)
		}
		if result.Door, err = readByteBits(r, 3); err != nil {
			return result, fmt.Errorf("vehicle in/out door: %w", err)
		}
	case VehicleNotifyInAbort:
		if result.Door, err = readByteBits(r, 3); err != nil {
			return result, fmt.Errorf("vehicle in/out abort door: %w", err)
		}
		if result.DoorRatio, err = readDoorRatio(r); err != nil {
			return result, fmt.Errorf("vehicle in/out abort door ratio: %w", err)
		}
	case VehicleNotifyJackAbort:
		if result.Door, err = readByteBits(r, 3); err != nil {
			return result, fmt.Errorf("vehicle in/out jack door: %w", err)
		}
		if result.DoorRatio, err = readDoorRatio(r); err != nil {
			return result, fmt.Errorf("vehicle in/out jack door ratio: %w", err)
		}
		if result.StartedJacking, err = r.Bit(); err != nil {
			return result, fmt.Errorf("vehicle in/out jack started: %w", err)
		}
	case VehicleRequestOut:
		result.Door, err = readByteBits(r, 2)
		if err != nil {
			return result, fmt.Errorf("vehicle in/out out door: %w", err)
		}
	}
	return result, nil
}

func EncodeVehicleInOutReply(reply VehicleInOutReply) (OutboundPacket, error) {
	w := &Writer{}
	if err := w.ElementID(reply.PedID); err != nil {
		return OutboundPacket{}, err
	}
	if err := w.ElementID(reply.VehicleID); err != nil {
		return OutboundPacket{}, err
	}
	w.Uint32Capped(uint32(reply.Seat), 4)
	w.Uint32Capped(uint32(reply.Action), 4)
	switch reply.Action {
	case VehicleRequestInConfirmed, VehicleRequestJackConfirmed:
		w.Uint32Capped(uint32(reply.Door), 3)
	case VehicleNotifyJackReturn:
		if err := w.ElementID(reply.PedIn); err != nil {
			return OutboundPacket{}, err
		}
		if err := w.ElementID(reply.PedOut); err != nil {
			return OutboundPacket{}, err
		}
	case VehicleAttemptFailed:
		w.Byte(reply.FailReason)
		if reply.FailReason == VehicleAttemptFailDistance && reply.CorrectPosition != nil {
			writePosition(w, *reply.CorrectPosition, 24)
		}
	case VehicleNotifyInAbortReturn:
		w.Uint32Capped(uint32(reply.Door), 3)
		writeDoorRatio(w, reply.DoorRatio)
	case VehicleRequestOutConfirmed:
		if reply.Door < 4 {
			w.Uint32Capped(uint32(reply.Door), 2)
		}
	}
	return OutboundPacket{ID: PacketVehicleInOut, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func DecodeVehicleDamageSync(payload []byte) (VehicleDamageSync, error) {
	r := NewReader(payload)
	id, err := r.ElementID()
	if err != nil {
		return VehicleDamageSync{}, fmt.Errorf("vehicle damage id: %w", err)
	}
	damage, err := readVehicleDamage(r)
	if err != nil {
		return VehicleDamageSync{}, err
	}
	return VehicleDamageSync{VehicleID: id, Damage: damage}, nil
}

func EncodeVehicleDamageSync(sync VehicleDamageSync) (OutboundPacket, error) {
	w := &Writer{}
	if err := w.ElementID(sync.VehicleID); err != nil {
		return OutboundPacket{}, err
	}
	writeVehicleDamage(w, sync.Damage)
	return OutboundPacket{ID: PacketVehicleDamageSync, Payload: w.Bytes(), Priority: PriorityMedium, Reliability: UnreliableSequenced}, nil
}

func DecodePlayerVehiclePureSync(profile Profile, wireVersion uint16, payload []byte) (PlayerVehiclePureSync, error) {
	return DecodePlayerVehicleMovement(profile, wireVersion, 0, payload)
}

// DecodePlayerVehicleMovement needs the authoritative model for old stock
// bitstreams which do not include a model in the payload.
func DecodePlayerVehicleMovement(profile Profile, wireVersion uint16, expectedModel uint16, payload []byte) (PlayerVehiclePureSync, error) {
	r := NewReader(payload)
	context, err := r.Byte()
	if err != nil {
		return PlayerVehiclePureSync{}, fmt.Errorf("vehicle puresync time context: %w", err)
	}
	keys, err := readSyncKeys(r, profile, wireVersion)
	if err != nil {
		return PlayerVehiclePureSync{}, err
	}
	model := int32(expectedModel)
	if profile.Codec == CodecNeon202608 || wireVersion >= 0x5f {
		model, err = r.Int32()
		if err != nil {
			return PlayerVehiclePureSync{}, err
		}
	}
	if model < 0 || model > 65535 || !IsSupportedVehicleModel(uint16(model)) {
		return PlayerVehiclePureSync{}, fmt.Errorf("vehicle puresync: unsupported model %d", model)
	}
	componentBits := 24
	if profile.Codec == CodecNeon202608 {
		componentBits = 25
	}
	position, err := readPosition(r, componentBits)
	if err != nil {
		return PlayerVehiclePureSync{}, fmt.Errorf("vehicle puresync position: %w", err)
	}
	if err := skipCameraOrientation(r, profile); err != nil {
		return PlayerVehiclePureSync{}, fmt.Errorf("vehicle puresync camera: %w", err)
	}
	seat, err := readByteBits(r, 4)
	if err != nil {
		return PlayerVehiclePureSync{}, fmt.Errorf("vehicle puresync seat: %w", err)
	}
	result := PlayerVehiclePureSync{Keys: keys, TimeContext: context, RemoteModel: model, Position: position, Seat: seat}
	if model == 425 && seat != 0 {
		return result, fmt.Errorf("vehicle puresync: Hunter has no passenger seats")
	}
	if seat == 0 {
		if result.Rotation, err = readRotationDegrees(r); err != nil {
			return result, fmt.Errorf("vehicle puresync rotation: %w", err)
		}
		if result.Velocity, err = readVelocity(r); err != nil {
			return result, fmt.Errorf("vehicle puresync velocity: %w", err)
		}
		if result.TurnVelocity, err = readVelocity(r); err != nil {
			return result, fmt.Errorf("vehicle puresync turn velocity: %w", err)
		}
		if result.VehicleHealth, err = readFloatAsBits(r, 12, 0, 2047.5); err != nil {
			return result, fmt.Errorf("vehicle puresync health: %w", err)
		}
		for {
			hasTrailer, readErr := r.Bit()
			if readErr != nil {
				return result, fmt.Errorf("vehicle puresync trailer flag: %w", readErr)
			}
			if !hasTrailer {
				break
			}
			return result, fmt.Errorf("vehicle puresync: trailers are not supported")
		}
	}
	if hasDamageSource, readErr := r.Bit(); readErr != nil {
		return result, fmt.Errorf("vehicle puresync damage source flag: %w", readErr)
	} else if hasDamageSource {
		if _, readErr = r.ElementID(); readErr != nil {
			return result, fmt.Errorf("vehicle puresync damager: %w", readErr)
		}
		if _, readErr = readUintBits(r, 6); readErr != nil {
			return result, fmt.Errorf("vehicle puresync damage weapon: %w", readErr)
		}
		if _, readErr = readUintBits(r, 3); readErr != nil {
			return result, fmt.Errorf("vehicle puresync damage bodypart: %w", readErr)
		}
	}
	if result.PlayerHealth, err = readFloatAsBits(r, 8, 0, 255); err != nil {
		return result, fmt.Errorf("vehicle puresync player health: %w", err)
	}
	if result.PlayerArmor, err = readFloatAsBits(r, 8, 0, 127.5); err != nil {
		return result, fmt.Errorf("vehicle puresync player armor: %w", err)
	}
	flags, err := readUintBits(r, 11)
	if err != nil {
		return result, fmt.Errorf("vehicle puresync flags: %w", err)
	}
	const (
		doingGangDrivebyMask = 1 << 1
		isAircraftMask       = 1 << 8
		hasWeaponMask        = 1 << 9
	)
	result.Flags = uint16(flags)
	if (flags&isAircraftMask != 0) != (model == 425) {
		return result, fmt.Errorf("vehicle puresync: aircraft flag/model mismatch")
	}
	if flags&hasWeaponMask != 0 {
		slot, readErr := readUintBits(r, 4)
		if readErr != nil {
			return result, fmt.Errorf("vehicle puresync weapon slot: %w", readErr)
		}
		if slot > 12 {
			return result, fmt.Errorf("vehicle puresync: invalid weapon slot")
		}
		result.WeaponSlot = byte(slot)
		if flags&doingGangDrivebyMask != 0 && slotHasAmmo(byte(slot)) {
			if profile.Codec == CodecNeon202608 || wireVersion >= 0x44 {
				result.TotalAmmo, err = r.CompressedUint16()
				if err != nil {
					return result, err
				}
			}
			result.ClipAmmo, err = r.CompressedUint16()
			if err != nil {
				return result, err
			}
			result.Aim, err = readAim(r, true)
			if err != nil {
				return result, err
			}
			result.Driveby, err = readByteBits(r, 2)
			if err != nil {
				return result, err
			}

		}
	}
	if seat == 0 && vehicleModelHasDoors(uint16(model)) {
		for door := 2; door < 6; door++ {
			if result.DoorRatios[door-2], err = readDoorRatio(r); err != nil {
				return result, fmt.Errorf("vehicle puresync door %d: %w", door, err)
			}
		}
	}
	if flags&isAircraftMask != 0 {
		if result.AircraftLeft, err = r.Bit(); err != nil {
			return result, fmt.Errorf("vehicle puresync aircraft left: %w", err)
		}
		if result.AircraftRight, err = r.Bit(); err != nil {
			return result, fmt.Errorf("vehicle puresync aircraft right: %w", err)
		}
	}
	if profile.Codec == CodecNeon202608 || wireVersion >= 0x87 {
		if result.OnFire, err = r.Bit(); err != nil {
			return result, fmt.Errorf("vehicle puresync fire: %w", err)
		}
	}
	return result, paddingOnly(r)
}

func EncodeReturnSyncInVehicle(profile Profile, position, rotation Vector3) (OutboundPacket, error) {
	if !finitePosition(position.X) || !finitePosition(position.Y) || !finitePosition(position.Z) {
		return OutboundPacket{}, fmt.Errorf("return sync vehicle position is outside protocol limits: %v, %v, %v", position.X, position.Y, position.Z)
	}
	w := &Writer{}
	w.Bit(true)
	componentBits := 24
	if profile.Codec == CodecNeon202608 {
		componentBits = 25
	}
	writePosition(w, position, componentBits)
	writeRotationDegrees(w, rotation)
	return OutboundPacket{ID: PacketReturnSync, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: Reliable}, nil
}

func readVehicleDamage(r *Reader) (VehicleDamage, error) {
	var damage VehicleDamage
	if err := readPartStates(r, damage.DoorChanged[:], damage.Doors[:], 3); err != nil {
		return damage, fmt.Errorf("vehicle damage doors: %w", err)
	}
	if err := readPartStates(r, damage.WheelChanged[:], damage.Wheels[:], 2); err != nil {
		return damage, fmt.Errorf("vehicle damage wheels: %w", err)
	}
	if err := readPartStates(r, damage.PanelChanged[:], damage.Panels[:], 2); err != nil {
		return damage, fmt.Errorf("vehicle damage panels: %w", err)
	}
	if err := readPartStates(r, damage.LightChanged[:], damage.Lights[:], 2); err != nil {
		return damage, fmt.Errorf("vehicle damage lights: %w", err)
	}
	return damage, nil
}

func writeVehicleDamage(w *Writer, damage VehicleDamage) {
	writePartStates(w, damage.DoorChanged[:], damage.Doors[:], 3)
	writePartStates(w, damage.WheelChanged[:], damage.Wheels[:], 2)
	writePartStates(w, damage.PanelChanged[:], damage.Panels[:], 2)
	writePartStates(w, damage.LightChanged[:], damage.Lights[:], 2)
}

func readPartStates(r *Reader, changed []bool, states []byte, bits int) error {
	for index := range states {
		isChanged, err := r.Bit()
		if err != nil {
			return err
		}
		changed[index] = isChanged
		if isChanged {
			value, readErr := readByteBits(r, bits)
			if readErr != nil {
				return readErr
			}
			states[index] = value
		}
	}
	return nil
}

func writePartStates(w *Writer, changed []bool, states []byte, bits int) {
	mask := byte((1 << uint(bits)) - 1)
	for index, value := range states {
		w.Bit(changed[index])
		if changed[index] {
			w.Uint32Capped(uint32(value&mask), bits)
		}
	}
}

func skipCameraOrientation(r *Reader, profile Profile) error {
	if _, err := readFloatAsBits(r, 8, -math.Pi, math.Pi); err != nil {
		return err
	}
	if _, err := readFloatAsBits(r, 8, -math.Pi, math.Pi); err != nil {
		return err
	}
	if _, err := r.Bit(); err != nil {
		return err
	}
	index, err := readUintBits(r, 2)
	if err != nil {
		return err
	}
	bitsByIndex := [4]int{3, 5, 9, 14}
	rangeByIndex := [4]float32{4, 16, 256, 8192}
	// Neon ExtendedWorldPositions (0x31, included in the pinned 0x3d
	// profile) also widens the largest camera-offset bucket, not just XY.
	if profile.Codec == CodecNeon202608 {
		bitsByIndex[3], rangeByIndex[3] = 15, 16384
	}
	for component := 0; component < 3; component++ {
		if _, err := readFloatAsBits(r, bitsByIndex[index], -rangeByIndex[index], rangeByIndex[index]); err != nil {
			return err
		}
	}
	return nil
}

func readPosition(r *Reader, componentBits int) (Vector3, error) {
	x, err := readFixedPositionComponent(r, componentBits)
	if err != nil {
		return Vector3{}, err
	}
	y, err := readFixedPositionComponent(r, componentBits)
	if err != nil {
		return Vector3{}, err
	}
	z, err := r.Float32()
	if err != nil {
		return Vector3{}, err
	}
	if !finitePosition(x) || !finitePosition(y) || !finitePosition(z) {
		return Vector3{}, fmt.Errorf("position is outside protocol limits: %v, %v, %v", x, y, z)
	}
	return Vector3{X: x, Y: y, Z: z}, nil
}

func writePosition(w *Writer, position Vector3, componentBits int) {
	writeFixedPositionComponent(w, position.X, componentBits)
	writeFixedPositionComponent(w, position.Y, componentBits)
	w.Float32(position.Z)
}

func readRotationDegrees(r *Reader) (Vector3, error) {
	x, err := r.Uint16()
	if err != nil {
		return Vector3{}, err
	}
	y, err := r.Uint16()
	if err != nil {
		return Vector3{}, err
	}
	z, err := r.Uint16()
	if err != nil {
		return Vector3{}, err
	}
	return Vector3{X: decodeRotationDegrees(x), Y: decodeRotationDegrees(y), Z: decodeRotationDegrees(z)}, nil
}

func writeRotationDegrees(w *Writer, rotation Vector3) {
	w.Uint16(rotationDegrees(rotation.X))
	w.Uint16(rotationDegrees(rotation.Y))
	w.Uint16(rotationDegrees(rotation.Z))
}

func decodeRotationDegrees(value uint16) float32 {
	return float32(value) * (360.0 / 65536.0)
}

func readVelocity(r *Reader) (Vector3, error) {
	present, err := r.Bit()
	if err != nil {
		return Vector3{}, err
	}
	if !present {
		return Vector3{}, nil
	}
	magnitude, err := r.Float32()
	if err != nil {
		return Vector3{}, err
	}
	direction, err := readNormVector(r)
	if err != nil {
		return Vector3{}, err
	}
	velocity := Vector3{X: direction.X * magnitude, Y: direction.Y * magnitude, Z: direction.Z * magnitude}
	if magnitude < 0 || !validMotion(velocity) {
		return Vector3{}, fmt.Errorf("invalid velocity")
	}
	return velocity, nil
}

func readDoorRatio(r *Reader) (float32, error) {
	uncompressed, err := r.Bit()
	if err != nil {
		return 0, err
	}
	if uncompressed {
		return readFloatAsBits(r, 10, 0, 1)
	}
	notZero, err := r.Bit()
	if err != nil {
		return 0, err
	}
	if notZero {
		return 1, nil
	}
	return 0, nil
}

func writeDoorRatio(w *Writer, ratio float32) {
	if ratio <= 0 {
		w.Bit(false)
		w.Bit(false)
		return
	}
	if ratio >= 1 {
		w.Bit(false)
		w.Bit(true)
		return
	}
	w.Bit(true)
	writeFloatAsBits(w, ratio, 10, 0, 1)
}

func readFloat16(r *Reader, minimum, maximum float32) (float32, error) {
	value, err := r.Uint16()
	if err != nil {
		return 0, err
	}
	alpha := float32(value) / 65535
	return minimum + alpha*(maximum-minimum), nil
}

func readByteBits(r *Reader, bits int) (byte, error) {
	value, err := readUintBits(r, bits)
	return byte(value), err
}

func readUintBits(r *Reader, bits int) (uint32, error) {
	data, err := r.CappedLE(bits)
	if err != nil {
		return 0, err
	}
	var padded [4]byte
	copy(padded[:], data)
	return binary.LittleEndian.Uint32(padded[:]), nil
}

func slotHasAmmo(slot byte) bool {
	return slot >= 2 && slot <= 8
}
