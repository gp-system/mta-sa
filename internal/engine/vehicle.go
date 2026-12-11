package engine

import (
	"fmt"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type Vehicle struct {
	HasHydraulics    bool
	keySync          protocol.KeySyncVehicle
	HasNitro         bool
	SyncTimeContext  byte
	DoorRatios       [6]float32
	movement         protocol.PlayerVehiclePureSync
	GroupID          GroupID
	Red, Green, Blue byte
	ID               protocol.ElementID
	Model            uint16
	Position         protocol.Vector3
	Rotation         protocol.Vector3
	Interior         byte
	Dimension        uint16
	Health           float32
	OnFire           bool
	Doors            [6]byte
	Wheels           [4]byte
	Panels           [7]byte
	Lights           [4]byte
}

// RepairVehicle commits repaired state and sends the audited repair RPC.
func (s *Engine) RepairVehicle(id protocol.ElementID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	v, ok := s.vehicles[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown vehicle %d", id)
	}
	if v.SyncTimeContext == 0 {
		v.SyncTimeContext = 1
	}
	v.SyncTimeContext = nextTimeContext(v.SyncTimeContext)
	v.Health = 1000
	v.OnFire = false
	v.Doors = [6]byte{}
	v.Wheels = [4]byte{}
	v.Panels = [7]byte{}
	v.Lights = [4]byte{}
	v.DoorRatios = [6]float32{}
	v.movement.VehicleHealth = 1000
	v.movement.OnFire = false
	v.movement.DoorRatios = [4]float32{}
	s.vehicles[id] = v
	targets := s.spatialTargetsLocked(id, nil, true)
	s.mu.Unlock()
	packet, err := protocol.EncodeVehicleRepair(id, v.SyncTimeContext)
	if err != nil {
		return err
	}
	return s.sendPacketToPlayers(targets, packet)
}

// SetVehicleModel currently supports driver-only vehicles. Keeping passengers
// across models needs the per-model seat-capacity contract before it is safe.
func (s *Engine) SetVehicleModel(id protocol.ElementID, model uint16) error {
	packet, err := protocol.EncodeVehicleModel(id, model)
	if err != nil {
		return err
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	v, ok := s.vehicles[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown vehicle %d", id)
	}
	for _, p := range s.players {
		if p.OccupiedVehicle == id && p.OccupiedSeat > 0 {
			s.mu.Unlock()
			return fmt.Errorf("server: model change with passengers is not implemented")
		}
	}
	for _, p := range s.peds {
		if p.OccupiedVehicle == id && p.OccupiedSeat > 0 {
			s.mu.Unlock()
			return fmt.Errorf("server: model change with passengers is not implemented")
		}
	}
	if v.Model != model {
		if v.Model == 493 || model == 493 || v.Model == 425 || model == 425 {
			v.Wheels = [4]byte{}
		}
		v.Model = model
		v.HasNitro = false
		v.HasHydraulics = false
		v.keySync = protocol.KeySyncVehicle{}
		for _, p := range s.players {
			if p.OccupiedVehicle == id {
				p.keysAwaitingPureSync = true
			}
		}
		v.Doors = [6]byte{}
		v.DoorRatios = [6]float32{}
		v.movement.RemoteModel = int32(model)
		v.movement.DoorRatios = [4]float32{}
		s.vehicles[id] = v
	}
	targets := s.spatialTargetsLocked(id, nil, true)
	s.mu.Unlock()
	return s.sendPacketToPlayers(targets, packet)
}

// AddVehicleNitro implements the race 10x-nitro upgrade (1010). Serialize the
// state change with streaming so a new viewer cannot miss both add and RPC.
func (s *Engine) AddVehicleNitro(id protocol.ElementID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	v, ok := s.vehicles[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown vehicle %d", id)
	}
	if !protocol.IsSupportedVehicleModel(v.Model) || v.Model == 493 || v.Model == 425 {
		s.mu.Unlock()
		return fmt.Errorf("server: vehicle %d cannot use nitro", v.Model)
	}
	v.HasNitro = true
	s.vehicles[id] = v
	targets := s.spatialTargetsLocked(id, nil, true)
	s.mu.Unlock()
	p, err := protocol.EncodeVehicleUpgrade(id, 1010)
	if err != nil {
		return err
	}
	return s.sendPacketToPlayers(targets, p)
}

type VehicleOptions struct {
	HasHydraulics    bool
	GroupID          GroupID
	Model            uint16
	X, Y, Z          float32
	RotationZ        float32
	Interior         byte
	Dimension        uint16
	Red, Green, Blue byte
}

func (s *Engine) GetVehicleModel(id protocol.ElementID) (uint16, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.vehicles[id]
	return v.Model, ok
}

// CreateVehicleFor creates one authoritative vehicle element and streams it
// to the supplied joined clients. Recipient selection belongs to the game
// runtime so separate modes do not see one another's entities.
func (s *Engine) CreateVehicleFor(recipients []transport.ClientID, options VehicleOptions) (Vehicle, error) {
	if !protocol.IsSupportedVehicleModel(options.Model) {
		return Vehicle{}, fmt.Errorf("server: unsupported vehicle model %d", options.Model)
	}
	if options.HasHydraulics && (options.Model == 425 || options.Model == 493) {
		return Vehicle{}, fmt.Errorf("server: boat or helicopter cannot use hydraulics")
	}
	for _, v := range []float32{options.X, options.Y, options.Z, options.RotationZ} {
		if err := validateFinite("vehicle", v); err != nil {
			return Vehicle{}, err
		}
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if _, ok := s.groups[options.GroupID]; !ok {
		s.mu.Unlock()
		return Vehicle{}, fmt.Errorf("server: unknown group %d", options.GroupID)
	}
	id, err := s.allocateWorldElementIDLocked()
	if err != nil {
		s.mu.Unlock()
		return Vehicle{}, err
	}
	red, green, blue := options.Red, options.Green, options.Blue
	if red == 0 && green == 0 && blue == 0 {
		red, green, blue = 255, 255, 255
	}
	vehicle := Vehicle{ID: id, GroupID: options.GroupID, Model: options.Model, Position: protocol.Vector3{X: options.X, Y: options.Y, Z: options.Z}, Rotation: protocol.Vector3{Z: options.RotationZ}, Interior: options.Interior, Dimension: options.Dimension, Health: 1000, Red: red, Green: green, Blue: blue}
	vehicle.SyncTimeContext = 1
	vehicle.HasHydraulics = options.HasHydraulics
	s.vehicles[id] = vehicle
	s.elementGroups[id] = options.GroupID
	if recipients != nil {
		limit := make(map[transport.ClientID]uint64)
		for _, id := range recipients {
			if p := s.players[id]; p != nil {
				limit[id] = p.ConnectionID
			}
		}
		s.recipientLimits[vehicle.ID] = limit
	}
	s.mu.Unlock()
	return vehicle, s.reconcileStreamsLocked()
}
