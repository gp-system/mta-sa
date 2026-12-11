package protocol

import (
	"fmt"
	"math"
)

// KeySyncVehicle contains authoritative layout selectors and the driver's small
// vehicle state. Model and HasHydraulics are context, never read from the packet.
// See docs/roadmap/vehicle-keysync.md for the pinned bidirectional source audit.
type KeySyncVehicle struct {
	Model                       uint16
	HasHydraulics               bool
	TurretX, TurretY            float32
	RightStickX, RightStickY    int16
	AircraftLeft, AircraftRight bool
}

func keySyncHasTurret(model uint16) bool {
	switch model {
	case 432, 601, 407:
		return true
	}
	return false
}

func keySyncIsAircraft(model uint16) bool {
	switch model {
	case 417, 425, 447, 460, 464, 465, 469, 476, 487, 488, 497, 501,
		511, 512, 513, 519, 520, 539, 548, 553, 563, 577, 592, 593:
		return true
	}
	return false
}

func readKeySyncVehicle(r *Reader, context KeySyncVehicle) (s KeySyncVehicle, err error) {
	if context.Model < 400 || context.Model > 611 {
		return s, fmt.Errorf("keysync: vehicle context is required")
	}
	s.Model, s.HasHydraulics = context.Model, context.HasHydraulics
	if keySyncHasTurret(s.Model) {
		for _, target := range []*float32{&s.TurretX, &s.TurretY} {
			var value uint16
			if value, err = r.Uint16(); err != nil {
				return s, fmt.Errorf("keysync turret: %w", err)
			}
			*target = float32(int16(value)) / (float32(32767) / float32(math.Pi))
		}
	}
	if s.HasHydraulics {
		for _, target := range []*int16{&s.RightStickX, &s.RightStickY} {
			var value uint16
			if value, err = r.Uint16(); err != nil {
				return s, fmt.Errorf("keysync hydraulics: %w", err)
			}
			*target = int16(value)
		}
	}
	if keySyncIsAircraft(s.Model) {
		if s.AircraftLeft, err = r.Bit(); err != nil {
			return s, fmt.Errorf("keysync aircraft left: %w", err)
		}
		if s.AircraftRight, err = r.Bit(); err != nil {
			return s, fmt.Errorf("keysync aircraft right: %w", err)
		}
	}
	return
}

func writeKeySyncVehicle(w *Writer, s KeySyncVehicle) error {
	if s.Model < 400 || s.Model > 611 || !finiteScalars(s.TurretX, s.TurretY) {
		return fmt.Errorf("keysync: invalid vehicle context/state")
	}
	if keySyncHasTurret(s.Model) {
		for _, angle := range []float32{s.TurretX, s.TurretY} {
			value := angle * (float32(32767) / float32(math.Pi))
			if value < -32768 || value > 32767 {
				return fmt.Errorf("keysync: turret angle out of range")
			}
			w.Uint16(uint16(int16(value)))
		}
	}
	if s.HasHydraulics {
		w.Uint16(uint16(s.RightStickX))
		w.Uint16(uint16(s.RightStickY))
	}
	if keySyncIsAircraft(s.Model) {
		w.Bit(s.AircraftLeft)
		w.Bit(s.AircraftRight)
	}
	return nil
}
