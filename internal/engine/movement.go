package engine

import (
	"errors"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
	"sort"
)

func (s *Engine) replicateMovement(source Player, sync protocol.PlayerPureSync) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	current := s.players[source.ID]
	if current == nil || current.ConnectionID != source.ConnectionID || current.streamEpoch != source.streamEpoch || current.SyncTimeContext != source.SyncTimeContext {
		s.mu.RUnlock()
		return nil
	}
	targets := s.spatialTargetsLocked(source.ElementID, nil, true)
	s.mu.RUnlock()
	return s.encodeMovementTargets(targets, source.ID, func(target Player) (protocol.OutboundPacket, error) {
		return protocol.EncodePlayerMovement(target.profile, target.WireVersion, source.ElementID, uint16(min(source.Ping, 65535)), sync)
	})
}
func (s *Engine) handlePlayerKeySync(ctx Context, p *Player, payload []byte) error {
	s.mu.RLock()
	// Keys carry neither a time context nor vehicle ID. After a server-driven
	// layout transition, wait for matching puresync before interpreting them.
	if p.State != StateJoined || !p.Spawned || p.keysAwaitingPureSync {
		s.mu.RUnlock()
		return nil
	}
	profile, wire := p.profile, p.WireVersion
	vehicleID, seat, epoch, timeContext := p.OccupiedVehicle, p.OccupiedSeat, p.streamEpoch, p.SyncTimeContext
	vehicle, inVehicle := s.vehicles[vehicleID]
	var vehicleContext protocol.KeySyncVehicle
	if inVehicle && seat == 0 {
		vehicleContext = protocol.KeySyncVehicle{Model: vehicle.Model, HasHydraulics: vehicle.HasHydraulics}
	}
	s.mu.RUnlock()
	sync, err := protocol.DecodePlayerKeySyncWithVehicle(profile, wire, payload, vehicleContext)
	if err != nil {
		return err
	}
	s.mu.Lock()
	currentVehicle, stillInVehicle := s.vehicles[vehicleID]
	if s.players[p.ID] != p || p.State != StateJoined || !p.Spawned || p.keysAwaitingPureSync || p.streamEpoch != epoch || p.SyncTimeContext != timeContext || p.OccupiedVehicle != vehicleID || p.OccupiedSeat != seat || inVehicle != stillInVehicle || (inVehicle && (currentVehicle.Model != vehicle.Model || currentVehicle.HasHydraulics != vehicle.HasHydraulics)) {
		s.mu.Unlock()
		return nil
	}
	previous := clonePlayer(*p)
	p.Rotation = sync.Rotation
	p.CameraRotation = sync.CameraRotation
	p.Ducked = sync.Flags&1 != 0
	p.Choking = sync.Flags&2 != 0
	var previousVehicle, updatedVehicle *Vehicle
	if inVehicle && seat == 0 {
		before := currentVehicle
		previousVehicle = &before
		if sync.Flags&8 != 0 {
			currentVehicle.keySync = sync.Vehicle
		}
		// The outgoing flag is authoritative, as in CKeysyncPacket::Write.
		sync.Flags |= 8
		sync.Vehicle = currentVehicle.keySync
		sync.Vehicle.Model = currentVehicle.Model
		sync.Vehicle.HasHydraulics = currentVehicle.HasHydraulics
		currentVehicle.keySync = sync.Vehicle
		s.vehicles[vehicleID] = currentVehicle
		updatedVehicle = &currentVehicle
	}
	if sync.Keys.Buttons&0x12 != 0 {
		if !sync.HasWeapon {
			p.CurrentWeaponSlot = 0
		} else if p.Weapons[sync.WeaponSlot].Type == sync.WeaponType {
			p.CurrentWeaponSlot = sync.WeaponSlot
			weapon := p.Weapons[sync.WeaponSlot]
			weapon.AmmoInClip = sync.ClipAmmo
			p.Weapons[sync.WeaponSlot] = weapon
		}
		// Never relay a weapon the authoritative player does not own.
		if sync.WeaponSlot != p.CurrentWeaponSlot || p.Weapons[sync.WeaponSlot].Type != sync.WeaponType {
			sync.Flags &^= 4
			sync.WeaponSlot = p.CurrentWeaponSlot
			sync.WeaponType = p.Weapons[sync.WeaponSlot].Type
			sync.ClipAmmo = p.Weapons[sync.WeaponSlot].AmmoInClip
			sync.Aim = p.lastKeys.Aim
			sync.Driveby = p.lastKeys.Driveby
		}
	}
	p.lastKeys = sync
	copy := clonePlayer(*p)
	s.mu.Unlock()
	accepted := cloneAcceptedSync(AcceptedSync{PreviousPlayer: previous, Player: copy, Keys: &sync, PreviousVehicle: previousVehicle, Vehicle: updatedVehicle})
	s.dispatcher.publishSync(accepted)
	s.handler.OnPlayerSync(ctx, accepted)
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	current := s.players[copy.ID]
	if current == nil || current.State != StateJoined || current.ConnectionID != copy.ConnectionID || current.streamEpoch != copy.streamEpoch || !current.Spawned || current.SyncTimeContext != copy.SyncTimeContext || current.OccupiedVehicle != vehicleID || current.OccupiedSeat != seat {
		s.mu.RUnlock()
		return nil
	}
	targets := s.spatialTargetsLocked(copy.ElementID, nil, true)
	if inVehicle {
		latest, ok := s.vehicles[vehicleID]
		if !ok || latest.Model != vehicle.Model || latest.HasHydraulics != vehicle.HasHydraulics {
			s.mu.RUnlock()
			return nil
		}
		filtered := targets[:0]
		for _, target := range targets {
			if s.spatialVisibleLocked(vehicleID, &target) && s.knownLocked(target.ID, vehicleID) {
				filtered = append(filtered, target)
			}
		}
		targets = filtered
	}
	s.mu.RUnlock()
	return s.encodeMovementTargets(targets, copy.ID, func(target Player) (protocol.OutboundPacket, error) {
		return protocol.EncodePlayerKeySync(target.profile, target.WireVersion, copy.ElementID, sync)
	})
}

func (s *Engine) replicateVehicleMovement(source Player, sync protocol.PlayerVehiclePureSync) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	p := s.players[source.ID]
	if p == nil || p.ConnectionID != source.ConnectionID || p.streamEpoch != source.streamEpoch || p.OccupiedVehicle != source.OccupiedVehicle || p.SyncTimeContext != source.SyncTimeContext {
		s.mu.RUnlock()
		return nil
	}
	targets := s.spatialTargetsLocked(source.ElementID, nil, true)
	filtered := targets[:0]
	for _, target := range targets {
		if target.ID != source.ID && s.spatialVisibleLocked(source.OccupiedVehicle, &target) && s.knownLocked(target.ID, source.OccupiedVehicle) {
			filtered = append(filtered, target)
		}
	}
	s.mu.RUnlock()
	return s.encodeMovementTargets(filtered, source.ID, func(target Player) (protocol.OutboundPacket, error) {
		return protocol.EncodeVehicleMovement(target.profile, target.WireVersion, source.ElementID, uint16(min(source.Ping, 65535)), sync)
	})
}
func (s *Engine) sendVehicleSpatial(targets []Player, reply protocol.VehicleInOutReply, packet protocol.OutboundPacket) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	var filtered []Player
	for _, target := range targets {
		p := s.players[target.ID]
		if p == nil || p.ConnectionID != target.ConnectionID {
			continue
		}
		if p.ElementID == reply.PedID || (s.spatialVisibleLocked(reply.PedID, p) && s.spatialVisibleLocked(reply.VehicleID, p) && s.knownLocked(p.ID, reply.PedID) && s.knownLocked(p.ID, reply.VehicleID)) {
			filtered = append(filtered, *p)
		}
	}
	s.mu.RUnlock()
	return s.sendPacketToPlayers(filtered, packet)
}

// encodeMovementTargets runs under streamMu. Workers only read immutable
// snapshots and encode; the caller alone commits ordered transport output.
func (s *Engine) encodeMovementTargets(targets []Player, source transport.ClientID, encode func(Player) (protocol.OutboundPacket, error)) error {
	type result struct {
		target Player
		packet protocol.OutboundPacket
		err    error
	}
	jobs := make(map[GroupID][]Player)
	for _, p := range targets {
		if p.ID != source {
			jobs[p.GroupID] = append(jobs[p.GroupID], p)
		}
	}
	batches, stats := streamBatch(s.config.Streaming, jobs, func(p Player) result { packet, err := encode(p); return result{p, packet, err} })
	s.recordStreamBatch(stats)
	groups := make([]GroupID, 0, len(batches))
	for g := range batches {
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i] < groups[j] })
	var failures []error
	for pending := true; pending; {
		pending = false
		for _, g := range groups {
			q := batches[g]
			if len(q) == 0 {
				continue
			}
			pending = true
			r := q[0]
			batches[g] = q[1:]
			if r.err == nil {
				r.err = s.send(r.target.ID, r.target.WireVersion, r.packet)
			}
			if r.err != nil {
				failures = append(failures, r.err)
				s.streamStats.Failures++
			} else {
				s.streamStats.Packets++
				s.streamStats.Bytes += uint64(len(r.packet.Payload))
			}
		}
	}
	return errors.Join(failures...)
}
