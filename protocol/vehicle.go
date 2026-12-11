package protocol

import (
	"fmt"
	"math"
)

type VehicleEntity struct {
	HasHydraulics bool
	HasNitro      bool
	TimeContext   byte
	Damage        VehicleDamage
	DoorRatios    [6]float32
	ID            ElementID
	ParentID      ElementID
	Model         uint16
	Position      Vector3
	Rotation      Vector3
	Interior      byte
	Dimension     uint16
	Health        float32
	Red           byte
	Green         byte
	Blue          byte
}

// EncodeVehicleEntityAdd writes a default, undamaged vehicle record using the
// CEntityAddPacket vehicle layout. The supported-model guard keeps optional,
// model-dependent turret/adjustable-property layouts out of this codec. Hunter
// has neither and uses the same door-ratio record as ordinary road vehicles.
func EncodeVehicleEntityAdd(profile Profile, wireVersion uint16, vehicle VehicleEntity) (OutboundPacket, error) {
	if !IsSupportedVehicleModel(vehicle.Model) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: vehicle model %d is not supported by the current entity codec", vehicle.Model)
	}
	if vehicle.HasHydraulics && (vehicle.Model == 425 || vehicle.Model == 493) {
		return OutboundPacket{}, fmt.Errorf("vehicle: boat or helicopter cannot use hydraulics")
	}
	if vehicle.ParentID == 0 {
		return OutboundPacket{}, fmt.Errorf("mta protocol: vehicle parent is required")
	}
	if !validMotion(vehicle.Rotation) || math.IsNaN(float64(vehicle.Health)) || math.IsInf(float64(vehicle.Health), 0) || vehicle.Health < 0 {
		return OutboundPacket{}, fmt.Errorf("vehicle: invalid rotation or health")
	}
	if !finitePosition(vehicle.Position.X) || !finitePosition(vehicle.Position.Y) || !finitePosition(vehicle.Position.Z) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid vehicle position")
	}
	w := &Writer{}
	w.CompressedUint32(1)
	if err := w.ElementID(vehicle.ID); err != nil {
		return OutboundPacket{}, err
	}
	w.Byte(2) // CElement::VEHICLE
	if err := w.ElementID(vehicle.ParentID); err != nil {
		return OutboundPacket{}, err
	}
	w.Byte(vehicle.Interior)
	w.CompressedUint16(vehicle.Dimension)
	w.Bit(false) // not attached
	w.Bit(true)  // collisions enabled
	if profile.Codec == CodecNeon202608 || wireVersion >= 0x56 {
		w.Bit(true) // call propagation enabled
	}
	w.CompressedUint16(0) // custom data count
	w.CompressedUint16(0) // empty element name
	context := vehicle.TimeContext
	if context == 0 {
		context = 1
	}
	w.Byte(context)

	positionBits := 24
	if profile.Codec == CodecNeon202608 {
		positionBits = 25
	}
	writeFixedPositionComponent(w, vehicle.Position.X, positionBits)
	writeFixedPositionComponent(w, vehicle.Position.Y, positionBits)
	w.Float32(vehicle.Position.Z)
	w.Uint16(rotationDegrees(vehicle.Rotation.X))
	w.Uint16(rotationDegrees(vehicle.Rotation.Y))
	w.Uint16(rotationDegrees(vehicle.Rotation.Z))
	if profile.Codec == CodecNeon202608 {
		w.Uint16(vehicle.Model)
	} else {
		w.Byte(byte(vehicle.Model - 400))
	}
	health := vehicle.Health
	writePositiveFloatAsBits(w, health, 12, 0, 2047.5)
	if profile.Codec == CodecNeon202608 || wireVersion >= 0x73 {
		w.Uint32Capped(0, 2) // intact blow state
	}
	w.Uint32Capped(0, 2) // one RGB color follows
	w.Byte(vehicle.Red)
	w.Byte(vehicle.Green)
	w.Byte(vehicle.Blue)
	w.Uint32Capped(3, 2) // no paintjob
	for _, part := range []struct {
		values []byte
		bits   int
	}{{vehicle.Damage.Doors[:], 3}, {vehicle.Damage.Wheels[:], 2}, {vehicle.Damage.Panels[:], 2}, {vehicle.Damage.Lights[:], 2}} {
		for _, state := range part.values {
			if int(state) >= 1<<part.bits {
				return OutboundPacket{}, fmt.Errorf("vehicle: invalid damage state")
			}
			w.Uint32Capped(uint32(state), part.bits)
		}
	}
	w.Byte(255) // random/default variant 1
	w.Byte(255) // random/default variant 2
	if vehicleModelHasDoors(vehicle.Model) {
		for _, ratio := range vehicle.DoorRatios {
			if math.IsNaN(float64(ratio)) || ratio < 0 || ratio > 1 {
				return OutboundPacket{}, fmt.Errorf("vehicle: invalid door ratio")
			}
			writeDoorRatio(w, ratio)
		}
	}
	upgradeCount := byte(0)
	if vehicle.HasNitro {
		upgradeCount++
	}
	if vehicle.HasHydraulics {
		upgradeCount++
	}
	w.Byte(upgradeCount)
	if vehicle.HasNitro {
		if vehicle.Model == 493 || vehicle.Model == 425 {
			return OutboundPacket{}, fmt.Errorf("vehicle: boat or helicopter cannot use nitro")
		}
		w.Byte(10) // official entity writer stores upgrade ID minus 1000
	}
	if vehicle.HasHydraulics {
		w.Byte(87) // upgrade 1087 minus 1000
	}
	w.Raw([]byte("NEWGEN  "))
	w.Uint32Capped(0, 2) // light override
	// landing gear, siren, explodable tank, engine, locked, undamageable,
	// damage proof, frozen, derailed, derailable, train direction, taxi light
	for _, flag := range []bool{true, false, true, false, false, false, false, false, false, true, false, false} {
		w.Bit(flag)
	}
	w.CompressedByte(0) // alpha delta: 255 - 255
	w.Bit(false)        // default white headlights
	w.Bit(false)        // stock handling
	w.Bit(false)        // no custom siren configuration
	return OutboundPacket{ID: PacketEntityAdd, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

func rotationDegrees(value float32) uint16 {
	degrees := math.Mod(float64(value), 360)
	if degrees < 0 {
		degrees += 360
	}
	return uint16(degrees * (65536.0 / 360.0))
}

// IsSupportedVehicleModel covers ordinary road cars, Jetmax and the audited
// Hunter (425). Other aircraft, trains, bikes and adjustable/turret models
// require their own audited layouts and remain rejected.
func IsSupportedVehicleModel(model uint16) bool {
	if model == 425 {
		return true
	} // Audited Hunter: no turret/adjustable layout.
	_, supported := supportedVehicleModels[model]
	return supported
}

func vehicleModelHasDoors(model uint16) bool {
	if model == 425 {
		return true
	}
	_, hasDoors := doorVehicleModels[model]
	return hasDoors
}

var supportedVehicleModels = map[uint16]struct{}{
	400: {}, 401: {}, 402: {}, 404: {}, 405: {}, 409: {}, 410: {}, 411: {}, 412: {}, 413: {}, 414: {}, 415: {}, 416: {}, 418: {}, 419: {}, 420: {}, 421: {}, 422: {}, 423: {}, 426: {}, 427: {}, 428: {}, 429: {}, 431: {}, 433: {}, 434: {}, 436: {}, 437: {}, 438: {}, 439: {}, 440: {}, 442: {}, 445: {}, 451: {}, 455: {}, 456: {}, 458: {}, 459: {}, 466: {}, 467: {}, 470: {}, 474: {}, 475: {}, 477: {}, 478: {}, 479: {}, 480: {}, 482: {}, 483: {}, 489: {}, 490: {}, 491: {}, 492: {}, 493: {}, 494: {}, 495: {}, 496: {}, 498: {}, 499: {}, 500: {}, 502: {}, 503: {}, 505: {}, 506: {}, 507: {}, 508: {}, 514: {}, 515: {}, 516: {}, 517: {}, 518: {}, 526: {}, 527: {}, 528: {}, 529: {}, 533: {}, 534: {}, 535: {}, 536: {}, 540: {}, 541: {}, 542: {}, 543: {}, 544: {}, 545: {}, 546: {}, 547: {}, 549: {}, 550: {}, 551: {}, 552: {}, 554: {}, 555: {}, 558: {}, 559: {}, 560: {}, 561: {}, 562: {}, 565: {}, 566: {}, 567: {}, 575: {}, 576: {}, 578: {}, 579: {}, 580: {}, 582: {}, 585: {}, 587: {}, 588: {}, 589: {}, 596: {}, 597: {}, 598: {}, 599: {}, 600: {}, 602: {}, 603: {}, 604: {}, 605: {}, 609: {},
}

var doorVehicleModels = map[uint16]struct{}{
	400: {}, 401: {}, 402: {}, 404: {}, 405: {}, 409: {}, 410: {}, 411: {}, 412: {}, 413: {}, 414: {}, 415: {}, 416: {}, 418: {}, 419: {}, 420: {}, 421: {}, 422: {}, 423: {}, 426: {}, 427: {}, 428: {}, 429: {}, 431: {}, 433: {}, 434: {}, 436: {}, 437: {}, 438: {}, 439: {}, 440: {}, 442: {}, 445: {}, 451: {}, 455: {}, 456: {}, 458: {}, 459: {}, 466: {}, 467: {}, 470: {}, 474: {}, 475: {}, 477: {}, 478: {}, 479: {}, 480: {}, 482: {}, 483: {}, 489: {}, 490: {}, 491: {}, 492: {}, 494: {}, 495: {}, 496: {}, 498: {}, 499: {}, 500: {}, 502: {}, 503: {}, 505: {}, 506: {}, 507: {}, 508: {}, 514: {}, 515: {}, 516: {}, 517: {}, 518: {}, 526: {}, 527: {}, 528: {}, 529: {}, 533: {}, 534: {}, 535: {}, 536: {}, 540: {}, 541: {}, 542: {}, 543: {}, 544: {}, 545: {}, 546: {}, 547: {}, 549: {}, 550: {}, 551: {}, 552: {}, 554: {}, 555: {}, 558: {}, 559: {}, 560: {}, 561: {}, 562: {}, 565: {}, 566: {}, 567: {}, 575: {}, 576: {}, 578: {}, 579: {}, 580: {}, 582: {}, 585: {}, 587: {}, 588: {}, 589: {}, 596: {}, 597: {}, 598: {}, 599: {}, 600: {}, 602: {}, 603: {}, 604: {}, 605: {}, 609: {},
}
