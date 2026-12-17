package engine

import (
	"errors"
	"fmt"
	"sort"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

// streamMu serializes stream transitions and their sends. mu protects state;
// transport calls never run under mu. A transition is complete only once all
// removal/create attempts have finished. Failed sends retain the previous known
// state, so a later reconciliation retries instead of sending sync to strangers.
type streamEntity struct {
	Kind    ElementType
	Player  Player
	Vehicle Vehicle
	Pickup  Pickup
}

func (s *Engine) spatialVisibleLocked(id protocol.ElementID, viewer *Player) bool {
	return s.spatialVisibleWithOwnerLocked(id, viewer, s.playerByElementLocked(id))
}

func (s *Engine) spatialVisibleWithOwnerLocked(id protocol.ElementID, viewer, owner *Player) bool {
	if viewer == nil || viewer.State != StateJoined {
		return false
	}
	if owner != nil && owner.ID == viewer.ID {
		return true
	}
	group := s.elementGroups[id]
	if owner != nil {
		group = owner.GroupID
	}
	if group != viewer.GroupID && !s.groupShares[id][viewer.GroupID] {
		return false
	}
	if visible, ok := s.elementVisibleTo[id][viewer.ID]; ok && !visible {
		return false
	}
	if limit, ok := s.recipientLimits[id]; ok {
		if conn, allowed := limit[viewer.ID]; !allowed || conn != viewer.ConnectionID {
			return false
		}
	}
	var interior byte
	var dimension uint16
	switch {
	case owner != nil:
		if owner.State != StateJoined || viewer.HideOtherPlayers {
			return false
		}
		interior, dimension = owner.Interior, owner.Dimension
	case s.vehicles[id].ID != 0:
		v := s.vehicles[id]
		interior, dimension = v.Interior, v.Dimension
	case s.pickups[id].ID != 0:
		p := s.pickups[id]
		interior, dimension = p.Interior, p.Dimension
	case s.peds[id].ID != 0:
		p := s.peds[id]
		interior, dimension = p.Interior, p.Dimension
	default:
		return false
	}
	if interior != viewer.Interior || dimension != viewer.Dimension {
		return false
	}
	// An occupant can only be created after its vehicle is visible. Dependencies
	// narrow visibility; they never grant access through a group boundary.
	if owner != nil && validElementRef(owner.OccupiedVehicle) {
		return s.spatialVisibleLocked(owner.OccupiedVehicle, viewer)
	}
	return true
}
func (s *Engine) knownLocked(viewer transport.ClientID, id protocol.ElementID) bool {
	return s.knownWithOwnerLocked(viewer, id, s.playerByElementLocked(id))
}
func (s *Engine) knownWithOwnerLocked(viewer transport.ClientID, id protocol.ElementID, owner *Player) bool {
	if p := s.players[viewer]; p != nil && p.ElementID == id {
		return true
	}
	known, ok := s.known[viewer][id]
	if ok && owner != nil {
		return known.Player.ConnectionID == owner.ConnectionID && known.Player.streamEpoch == owner.streamEpoch
	}
	return ok
}
func (s *Engine) spatialTargetsLocked(id protocol.ElementID, recipients []transport.ClientID, known bool) []Player {
	var out []Player
	owner := s.playerByElementLocked(id)
	var seen map[transport.ClientID]bool
	if recipients != nil {
		seen = make(map[transport.ClientID]bool)
	}
	add := func(p *Player) {
		if p != nil && !seen[p.ID] && (!known || s.knownWithOwnerLocked(p.ID, id, owner)) && s.spatialVisibleWithOwnerLocked(id, p, owner) {
			if seen != nil {
				seen[p.ID] = true
			}
			out = append(out, clonePlayer(*p))
		}
	}
	if recipients == nil {
		for _, p := range s.players {
			add(p)
		}
	} else {
		for _, id := range recipients {
			add(s.players[id])
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (s *Engine) reconcileStreams() error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	return s.reconcileStreamsLocked()
}
func (s *Engine) reconcileStreamsLocked() error { return s.reconcileRemovalLocked(0) }

func (s *Engine) reconcileRemovalLocked(kicked protocol.ElementID) (result error) {
	defer func() { s.streamRetry = result != nil }()
	s.mu.RLock()
	players := s.joinedPlayersLocked(nil)
	sort.Slice(players, func(i, j int) bool { return players[i].ID < players[j].ID })
	desired := make(map[transport.ClientID]map[protocol.ElementID]streamEntity, len(players))
	previous := make(map[transport.ClientID]map[protocol.ElementID]streamEntity, len(players))
	for _, viewer := range players {
		want := make(map[protocol.ElementID]streamEntity)
		for id, v := range s.vehicles {
			if s.spatialVisibleWithOwnerLocked(id, &viewer, nil) {
				want[id] = streamEntity{Kind: ElementVehicle, Vehicle: v}
			}
		}
		for id, p := range s.pickups {
			if s.spatialVisibleWithOwnerLocked(id, &viewer, nil) {
				want[id] = streamEntity{Kind: ElementPickup, Pickup: p}
			}
		}
		for _, p := range s.players {
			if p.ID != viewer.ID && s.spatialVisibleWithOwnerLocked(p.ElementID, &viewer, p) {
				want[p.ElementID] = streamEntity{Kind: ElementPlayer, Player: clonePlayer(*p)}
			}
		}
		desired[viewer.ID] = want
		old := make(map[protocol.ElementID]streamEntity, len(s.known[viewer.ID]))
		for id, e := range s.known[viewer.ID] {
			old[id] = e
		}
		previous[viewer.ID] = old
	}
	s.mu.RUnlock()
	for _, viewer := range players {
		if validElementRef(viewer.cameraTarget) && viewer.cameraTarget != viewer.ElementID {
			if _, ok := desired[viewer.ID][viewer.cameraTarget]; !ok {
				packet, err := protocol.EncodeCameraTarget(protocol.CameraTarget{TimeContext: nextTimeContext(viewer.cameraTimeContext), TargetID: viewer.ElementID})
				if err != nil {
					return err
				}
				if err = s.send(viewer.ID, viewer.WireVersion, packet); err != nil {
					return err
				}
				s.mu.Lock()
				if p := s.players[viewer.ID]; p != nil {
					p.cameraTarget = p.ElementID
					p.cameraTimeContext = nextTimeContext(p.cameraTimeContext)
				}
				s.mu.Unlock()
			}
		}
	}
	jobs := make(map[GroupID][]streamJob)
	for _, viewer := range players {
		jobs[viewer.GroupID] = append(jobs[viewer.GroupID], streamJob{viewer, previous[viewer.ID], desired[viewer.ID], kicked})
	}
	batches, stats := streamBatch(s.encoders, jobs, planStreamJob)
	s.recordStreamBatch(stats)
	groups := make([]GroupID, 0, len(batches))
	for g := range batches {
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i] < groups[j] })
	queues := make(map[GroupID][]streamOperation)
	for g, batch := range batches {
		for _, ops := range batch {
			queues[g] = append(queues[g], ops...)
		}
	}
	var failures []error
	// Round-robin output gives each active group one packet per pass. Each
	// client's removal/create/dependency order is preserved within its group.
	for pending := true; pending; {
		pending = false
		for _, g := range groups {
			q := queues[g]
			if len(q) == 0 {
				continue
			}
			pending = true
			op := q[0]
			queues[g] = q[1:]
			if op.err != nil {
				failures = append(failures, op.err)
				s.streamStats.Failures++
				continue
			}
			s.mu.RLock()
			_, known := s.known[op.viewer.ID][op.id]
			allowed := true
			if !op.remove && !op.update && known {
				allowed = false
			}
			if op.update && (!known || !s.knownLocked(op.viewer.ID, op.id)) {
				allowed = false
			}
			if op.remove && !known {
				allowed = false
			}
			if op.remove && op.entity.Kind == ElementVehicle {
				for _, dependent := range s.known[op.viewer.ID] {
					if dependent.Kind == ElementPlayer && dependent.Player.OccupiedVehicle == op.id {
						allowed = false
						break
					}
				}
			}
			if op.entity.Kind == ElementPlayer && !op.remove && validElementRef(op.entity.Player.OccupiedVehicle) {
				allowed = allowed && s.knownLocked(op.viewer.ID, op.entity.Player.OccupiedVehicle)
			}
			s.mu.RUnlock()
			if !allowed {
				continue
			}
			if err := s.send(op.viewer.ID, op.viewer.WireVersion, op.packet); err != nil {
				failures = append(failures, fmt.Errorf("stream %d for %d: %w", op.id, op.viewer.ID, err))
				s.streamStats.Failures++
				continue
			}
			s.streamStats.Packets++
			s.streamStats.Bytes += uint64(len(op.packet.Payload))
			s.mu.Lock()
			if op.remove {
				delete(s.known[op.viewer.ID], op.id)
			} else if !op.update {
				if s.known[op.viewer.ID] == nil {
					s.known[op.viewer.ID] = make(map[protocol.ElementID]streamEntity)
				}
				s.known[op.viewer.ID][op.id] = op.entity
			}
			s.mu.Unlock()
		}
	}

	return errors.Join(failures...)
}
func streamIdentityChanged(a, b streamEntity) bool {
	if a.Kind != b.Kind {
		return true
	}
	switch a.Kind {
	case ElementPlayer:
		return a.Player.ConnectionID != b.Player.ConnectionID || a.Player.streamEpoch != b.Player.streamEpoch
	case ElementVehicle:
		return a.Vehicle.Interior != b.Vehicle.Interior || a.Vehicle.Dimension != b.Vehicle.Dimension
	case ElementPickup:
		return a.Pickup.Interior != b.Pickup.Interior || a.Pickup.Dimension != b.Pickup.Dimension
	}
	return false
}
func encodeStreamEntity(viewer Player, e streamEntity) (protocol.OutboundPacket, error) {
	switch e.Kind {
	case ElementPlayer:
		p := e.Player
		name := p.Nickname
		if name == "" {
			name = "???"
		}
		entity := protocol.PlayerEntity{ID: p.ElementID, Name: name, TimeContext: p.SyncTimeContext, BitStreamVersion: p.BitStreamVersion, Model: p.Model, Position: p.Position, Rotation: p.Rotation, Dimension: p.Dimension, Interior: p.Interior, Dead: !p.Spawned, Jetpack: p.WearingJetpack, Headless: p.Headless, Vehicle: p.OccupiedVehicle, Seat: p.OccupiedSeat, FightingStyle: p.FightingStyle}
		for i, w := range p.Weapons {
			entity.Weapons[i] = w.Type
		}
		return protocol.EncodePlayerList(viewer.profile, viewer.WireVersion, entity)
	case ElementVehicle:
		v := e.Vehicle
		return protocol.EncodeVehicleEntityAdd(viewer.profile, viewer.WireVersion, protocol.VehicleEntity{HasHydraulics: v.HasHydraulics, TimeContext: v.SyncTimeContext, HasNitro: v.HasNitro, ID: v.ID, ParentID: RootElementID, Model: v.Model, Position: v.Position, Rotation: v.Rotation, Interior: v.Interior, Dimension: v.Dimension, Health: v.Health, Red: v.Red, Green: v.Green, Blue: v.Blue, Damage: protocol.VehicleDamage{Doors: v.Doors, Wheels: v.Wheels, Panels: v.Panels, Lights: v.Lights}, DoorRatios: v.DoorRatios})
	case ElementPickup:
		return protocol.EncodePickupEntityAdd(viewer.profile, viewer.WireVersion, pickupProtocolEntity(e.Pickup))
	}
	return protocol.OutboundPacket{}, fmt.Errorf("unsupported stream entity %s", e.Kind)
}
func (s *Engine) sendSpatial(id protocol.ElementID, recipients []transport.ClientID, packet protocol.OutboundPacket) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	targets := s.spatialTargetsLocked(id, recipients, true)
	s.mu.RUnlock()
	return s.sendPacketToPlayers(targets, packet)
}
func (s *Engine) TriggerClientEvent(recipients []transport.ClientID, source protocol.ElementID, name string, args []protocol.LuaValue) error {
	packet, err := protocol.EncodeClientEvent(name, source, args)
	if err != nil {
		return err
	}
	return s.sendPacketToPlayers(s.joinedPlayers(recipients), packet)
}

func (s *Engine) SendClientEvent(recipients []transport.ClientID, name string, args []any) error {
	return s.TriggerClientEvent(recipients, RootElementID, name, args)
}

type streamJob struct {
	viewer    Player
	old, want map[protocol.ElementID]streamEntity
	kicked    protocol.ElementID
}
type streamOperation struct {
	viewer Player
	id     protocol.ElementID
	entity streamEntity
	remove bool
	update bool
	packet protocol.OutboundPacket
	err    error
}

func planStreamJob(job streamJob) []streamOperation {
	old, want := job.old, job.want
	var remove, add []protocol.ElementID
	for id, e := range old {
		n, ok := want[id]
		if !ok || streamIdentityChanged(e, n) {
			remove = append(remove, id)
		}
	}
	for id, e := range want {
		previous, ok := old[id]
		if !ok || streamIdentityChanged(previous, e) {
			add = append(add, id)
		}
	}
	sort.Slice(remove, func(i, j int) bool {
		a, b := old[remove[i]].Kind == ElementPlayer, old[remove[j]].Kind == ElementPlayer
		if a != b {
			return a
		}
		return remove[i] < remove[j]
	})
	sort.Slice(add, func(i, j int) bool {
		a, b := want[add[i]].Kind == ElementPlayer, want[add[j]].Kind == ElementPlayer
		if a != b {
			return !a
		}
		return add[i] < add[j]
	})
	out := make([]streamOperation, 0, len(remove)+len(add))
	for _, id := range remove {
		op := streamOperation{viewer: job.viewer, id: id, entity: old[id], remove: true}
		if op.entity.Kind == ElementPlayer {
			op.packet, op.err = protocol.EncodePlayerQuit(id, id == job.kicked)
		} else {
			op.packet, op.err = protocol.EncodeEntityRemove([]protocol.ElementID{id})
		}
		out = append(out, op)
	}
	for _, id := range add {
		op := streamOperation{viewer: job.viewer, id: id, entity: want[id]}
		op.packet, op.err = encodeStreamEntity(job.viewer, op.entity)
		out = append(out, op)
		if p := op.entity.Player; op.entity.Kind == ElementPlayer && p.Spawned {
			update := streamOperation{viewer: job.viewer, id: id, entity: op.entity, update: true}
			if validElementRef(p.OccupiedVehicle) {
				v := want[p.OccupiedVehicle].Vehicle
				movement := v.movement
				movement.RemoteModel = int32(v.Model)
				movement.TimeContext = p.SyncTimeContext
				movement.Seat = p.OccupiedSeat
				movement.Position = v.Position
				movement.Rotation = v.Rotation
				movement.VehicleHealth = v.Health
				movement.PlayerHealth = p.Health
				movement.PlayerArmor = p.Armor
				update.packet, update.err = protocol.EncodeVehicleMovement(job.viewer.profile, job.viewer.WireVersion, p.ElementID, uint16(min(p.Ping, 65535)), movement)
			} else {
				movement := p.lastOnFoot
				movement.TimeContext = p.SyncTimeContext
				movement.Position = p.Position
				movement.Rotation = p.Rotation
				movement.Health = p.Health
				movement.Armor = p.Armor
				movement.Flags &^= 1 << 5
				movement.Contact = protocol.InvalidElementID
				update.packet, update.err = protocol.EncodePlayerMovement(job.viewer.profile, job.viewer.WireVersion, p.ElementID, uint16(min(p.Ping, 65535)), movement)
			}
			out = append(out, update)
		}
	}
	return out
}
