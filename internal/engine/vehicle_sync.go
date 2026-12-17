package engine

import (
	"errors"
	"fmt"
	"math"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

const (
	vehicleActionNone byte = iota
	vehicleActionEntering
	vehicleActionExiting
)

type vehicleAction struct {
	Kind    byte
	Vehicle protocol.ElementID
	Seat    byte
}

func (s *Engine) handleVehicleInOut(ctx Context, player *Player, payload []byte) error {
	message, err := protocol.DecodeVehicleInOut(payload)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if player.State != StateJoined || !player.Spawned {
		s.mu.Unlock()
		return fmt.Errorf("VEHICLE_INOUT in state %s (spawned=%t)", player.State, player.Spawned)
	}
	if message.PedID != player.ElementID {
		reply, ok := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInvalid)
		s.mu.Unlock()
		if ok {
			return s.sendVehicleInOutTo(player.ID, player.WireVersion, reply)
		}
		return nil
	}
	reply, targets, err := s.applyVehicleInOutLocked(ctx, player, message)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return s.sendVehicleInOutTo(player.ID, player.WireVersion, reply)
	}
	return s.broadcastVehicleInOut(targets, reply)
}

func (s *Engine) applyVehicleInOutLocked(ctx Context, player *Player, message protocol.VehicleInOut) (protocol.VehicleInOutReply, []Player, error) {
	vehicle, exists := s.vehicles[message.VehicleID]
	if !exists || !s.spatialVisibleLocked(message.VehicleID, player) || !s.knownLocked(player.ID, message.VehicleID) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInvalid)
		return reply, nil, nil
	}
	if !protocol.IsSupportedVehicleModel(vehicle.Model) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailAction)
		return reply, nil, nil
	}
	switch message.Action {
	case protocol.VehicleRequestIn:
		return s.applyVehicleRequestInLocked(player, message, vehicle)
	case protocol.VehicleNotifyIn:
		return s.applyVehicleNotifyInLocked(player, message)
	case protocol.VehicleNotifyInAbort:
		return s.applyVehicleAbortLocked(player, message, protocol.VehicleNotifyInAbortReturn)
	case protocol.VehicleRequestOut:
		return s.applyVehicleRequestOutLocked(ctx, player, message)
	case protocol.VehicleNotifyOut:
		// Only a confirmed request may complete a voluntary exit.
		if s.vehicleActions[player.ID] != (vehicleAction{Kind: vehicleActionExiting, Vehicle: message.VehicleID, Seat: player.OccupiedSeat}) {
			reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInvalid)
			return reply, nil, nil
		}
		return s.applyVehicleNotifyOutLocked(player, message, protocol.VehicleNotifyOutReturn)
	case protocol.VehicleNotifyOutAbort:
		return s.applyVehicleAbortLocked(player, message, protocol.VehicleNotifyOutAbortReturn)
	case protocol.VehicleNotifyFellOff:
		return s.applyVehicleNotifyOutLocked(player, message, protocol.VehicleNotifyFellOffReturn)
	default:
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailAction)
		return reply, nil, nil
	}
}

func (s *Engine) applyVehicleRequestInLocked(player *Player, message protocol.VehicleInOut, vehicle Vehicle) (protocol.VehicleInOutReply, []Player, error) {
	if validElementRef(player.OccupiedVehicle) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInVehicle)
		return reply, nil, nil
	}
	if message.Seat > 3 || (vehicle.Model == 425 && message.Seat != 0) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailSeat)
		return reply, nil, nil
	}
	if vehicleSeatOccupiedLocked(s, message.VehicleID, message.Seat) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailSeat)
		return reply, nil, nil
	}
	if distance3(player.Position, vehicle.Position) > 50 {
		reply := protocol.VehicleInOutReply{
			PedID: player.ElementID, VehicleID: message.VehicleID, Seat: message.Seat,
			Action: protocol.VehicleAttemptFailed, FailReason: protocol.VehicleAttemptFailDistance,
			CorrectPosition: &vehicle.Position,
		}
		return reply, nil, nil
	}
	player.OccupiedVehicle = message.VehicleID
	player.OccupiedSeat = message.Seat
	player.keysAwaitingPureSync = true
	s.vehicleActions[player.ID] = vehicleAction{Kind: vehicleActionEntering, Vehicle: message.VehicleID, Seat: message.Seat}
	if message.Seat == 0 {
		s.elementSyncers[message.VehicleID] = player.ID
	}
	reply := protocol.VehicleInOutReply{
		PedID: player.ElementID, VehicleID: message.VehicleID, Seat: message.Seat,
		Action: protocol.VehicleRequestInConfirmed, Door: message.Door,
	}
	return reply, s.visibleJoinedPlayersLocked(message.VehicleID, 0), nil
}

func (s *Engine) applyVehicleNotifyInLocked(player *Player, message protocol.VehicleInOut) (protocol.VehicleInOutReply, []Player, error) {
	action := s.vehicleActions[player.ID]
	if action.Kind != vehicleActionEntering || action.Vehicle != message.VehicleID {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailAction)
		return reply, nil, nil
	}
	delete(s.vehicleActions, player.ID)
	reply := protocol.VehicleInOutReply{PedID: player.ElementID, VehicleID: message.VehicleID, Seat: player.OccupiedSeat, Action: protocol.VehicleNotifyInReturn}
	return reply, s.visibleJoinedPlayersLocked(message.VehicleID, 0), nil
}

func (s *Engine) applyVehicleRequestOutLocked(ctx Context, player *Player, message protocol.VehicleInOut) (protocol.VehicleInOutReply, []Player, error) {
	if player.OccupiedVehicle != message.VehicleID || !validElementRef(player.OccupiedVehicle) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInvalid)
		return reply, nil, nil
	}
	seat := player.OccupiedSeat
	message.Seat = seat
	group := s.elementGroups[message.VehicleID]
	event := &CustomEvent{
		Name: "onVehicleStartExit", Source: message.VehicleID, Group: &group,
		Arguments: []any{player.ElementID, int(seat), nil, int(message.Door)},
	}
	exit := &VehicleStartExitEvent{Context: ctx, Vehicle: s.vehicles[message.VehicleID], Player: clonePlayer(*player), Seat: seat, Door: message.Door}
	// Gameplay callbacks can call engine APIs, including removing the occupant.
	s.mu.Unlock()
	s.events.Trigger(ctx, event)
	exit.Cancelled = event.Cancelled
	if h, ok := s.handler.(VehicleStartExitHandler); ok {
		h.OnVehicleStartExit(exit)
	}
	event.Cancelled = event.Cancelled || exit.Cancelled
	s.mu.Lock()
	if s.players[player.ID] != player {
		return protocol.VehicleInOutReply{}, nil, errors.New("vehicle exit: player disconnected")
	}
	vehicle, exists := s.vehicles[message.VehicleID]
	if player.State != StateJoined || !player.Spawned || player.ElementID != message.PedID ||
		player.OccupiedVehicle != message.VehicleID || player.OccupiedSeat != seat ||
		!exists || !protocol.IsSupportedVehicleModel(vehicle.Model) ||
		!s.spatialVisibleLocked(message.VehicleID, player) || !s.knownLocked(player.ID, message.VehicleID) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInvalid)
		return reply, nil, nil
	}
	if event.Cancelled {
		delete(s.vehicleActions, player.ID)
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailScript)
		return reply, nil, nil
	}
	s.vehicleActions[player.ID] = vehicleAction{Kind: vehicleActionExiting, Vehicle: message.VehicleID, Seat: player.OccupiedSeat}
	reply := protocol.VehicleInOutReply{PedID: player.ElementID, VehicleID: message.VehicleID, Seat: player.OccupiedSeat, Action: protocol.VehicleRequestOutConfirmed, Door: message.Door}
	return reply, s.visibleJoinedPlayersLocked(message.VehicleID, 0), nil
}

func (s *Engine) applyVehicleNotifyOutLocked(player *Player, message protocol.VehicleInOut, response byte) (protocol.VehicleInOutReply, []Player, error) {
	if player.OccupiedVehicle != message.VehicleID || !validElementRef(player.OccupiedVehicle) {
		reply, _ := s.vehicleAttemptFailedLocked(player, message, protocol.VehicleAttemptFailInvalid)
		return reply, nil, nil
	}
	seat := player.OccupiedSeat
	delete(s.vehicleActions, player.ID)
	player.OccupiedVehicle = protocol.InvalidElementID
	player.OccupiedSeat = 0
	player.keysAwaitingPureSync = true
	reply := protocol.VehicleInOutReply{PedID: player.ElementID, VehicleID: message.VehicleID, Seat: seat, Action: response}
	return reply, s.visibleJoinedPlayersLocked(message.VehicleID, 0), nil
}

func (s *Engine) applyVehicleAbortLocked(player *Player, message protocol.VehicleInOut, response byte) (protocol.VehicleInOutReply, []Player, error) {
	seat := player.OccupiedSeat
	if action := s.vehicleActions[player.ID]; action.Kind == vehicleActionEntering {
		player.OccupiedVehicle = protocol.InvalidElementID
		player.OccupiedSeat = 0
		player.keysAwaitingPureSync = true
	}
	delete(s.vehicleActions, player.ID)
	reply := protocol.VehicleInOutReply{PedID: player.ElementID, VehicleID: message.VehicleID, Seat: seat, Action: response, Door: message.Door, DoorRatio: message.DoorRatio}
	return reply, s.visibleJoinedPlayersLocked(message.VehicleID, 0), nil
}

func (s *Engine) vehicleAttemptFailedLocked(player *Player, message protocol.VehicleInOut, reason byte) (protocol.VehicleInOutReply, bool) {
	vehicleID := message.VehicleID
	if vehicleID == 0 || vehicleID == protocol.InvalidElementID {
		vehicleID = RootElementID
	}
	return protocol.VehicleInOutReply{
		PedID: player.ElementID, VehicleID: vehicleID, Seat: message.Seat,
		Action: protocol.VehicleAttemptFailed, FailReason: reason,
	}, true
}

func (s *Engine) handleVehicleDamageSync(player *Player, payload []byte) error {
	sync, err := protocol.DecodeVehicleDamageSync(payload)
	if err != nil {
		return err
	}
	s.mu.Lock()
	vehicle, found := s.vehicles[sync.VehicleID]
	if !found || player.State != StateJoined || !player.Spawned {
		s.mu.Unlock()
		return nil
	}
	syncer, hasSyncer := s.elementSyncers[sync.VehicleID]
	authorized := player.OccupiedVehicle == sync.VehicleID && player.OccupiedSeat == 0
	authorized = authorized || (hasSyncer && syncer == player.ID)
	if !authorized {
		s.mu.Unlock()
		return nil
	}
	applyVehicleDamage(&vehicle, sync.Damage)
	s.vehicles[sync.VehicleID] = vehicle
	targets := s.visibleJoinedPlayersLocked(sync.VehicleID, player.ID)
	s.mu.Unlock()
	packet, err := protocol.EncodeVehicleDamageSync(sync)
	if err != nil {
		return err
	}
	ids := make([]transport.ClientID, 0, len(targets))
	for _, p := range targets {
		ids = append(ids, p.ID)
	}
	return s.sendSpatial(sync.VehicleID, ids, packet)
}

func (s *Engine) handlePlayerVehiclePureSyncContext(ctx Context, player *Player, payload []byte) error {
	s.mu.RLock()
	state := player.State
	spawned := player.Spawned
	profile := player.profile
	wireVersion := player.WireVersion
	expectedContext := player.SyncTimeContext
	vehicle, hasVehicle := s.vehicles[player.OccupiedVehicle]
	s.mu.RUnlock()
	if state != StateJoined || !spawned || !hasVehicle {
		return nil
	}
	if len(payload) > 0 && payload[0] != expectedContext {
		return nil
	}
	sync, err := protocol.DecodePlayerVehicleMovement(profile, wireVersion, vehicle.Model, payload)
	if err != nil {
		return err
	}
	if sync.TimeContext != expectedContext {
		return nil
	}
	s.mu.Lock()
	if (ctx.source != nil && !sameSource(player, *ctx.source)) || s.players[player.ID] != player || player.State != StateJoined || !player.Spawned || player.SyncTimeContext != sync.TimeContext {
		s.mu.Unlock()
		return nil
	}
	vehicle, found := s.vehicles[player.OccupiedVehicle]
	if !found || sync.Seat != player.OccupiedSeat || sync.RemoteModel != int32(vehicle.Model) || !s.spatialVisibleLocked(vehicle.ID, player) {
		s.mu.Unlock()
		return nil
	}
	previousVehicle := vehicle
	previous := clonePlayer(*player)
	player.keysAwaitingPureSync = false
	player.Position = sync.Position
	player.Health = sync.PlayerHealth
	player.Armor = sync.PlayerArmor
	if player.OccupiedSeat == 0 {
		vehicle.Position = sync.Position
		vehicle.Rotation = sync.Rotation
		vehicle.Health = sync.VehicleHealth
		vehicle.OnFire = sync.OnFire
		vehicle.movement = sync
		copy(vehicle.DoorRatios[2:], sync.DoorRatios[:])
		s.vehicles[vehicle.ID] = vehicle
		s.elementSyncers[vehicle.ID] = player.ID
	}
	player.pureSyncCount++
	sendReturn := player.pureSyncCount%4 == 0
	clientID := player.ID
	current := clonePlayer(*player)
	s.mu.Unlock()
	accepted := cloneAcceptedSync(AcceptedSync{PreviousPlayer: previous, Player: current, PreviousVehicle: &previousVehicle, Vehicle: &vehicle, InVehicle: &sync})
	s.dispatcher.publishSync(accepted)
	s.handler.OnPlayerSync(ctx, accepted)
	s.checkPickupContacts(ctx, clientID)
	var relayErr error
	if !ctx.relayed {
		relayErr = s.replicateVehicleMovement(current, sync)
	}
	if !sendReturn {
		return relayErr
	}
	packet, err := protocol.EncodeReturnSyncInVehicle(profile, vehicle.Position, vehicle.Rotation)
	if err != nil {
		return errors.Join(relayErr, err)
	}
	return errors.Join(relayErr, s.send(clientID, wireVersion, packet))
}

func applyVehicleDamage(vehicle *Vehicle, damage protocol.VehicleDamage) {
	for index, changed := range damage.DoorChanged {
		if changed {
			vehicle.Doors[index] = damage.Doors[index]
		}
	}
	for index, changed := range damage.WheelChanged {
		if changed {
			vehicle.Wheels[index] = damage.Wheels[index]
		}
	}
	for index, changed := range damage.PanelChanged {
		if changed {
			vehicle.Panels[index] = damage.Panels[index]
		}
	}
	for index, changed := range damage.LightChanged {
		if changed {
			vehicle.Lights[index] = damage.Lights[index]
		}
	}
}

func (s *Engine) sendVehicleInOutTo(client transport.ClientID, wireVersion uint16, reply protocol.VehicleInOutReply) error {
	packet, err := protocol.EncodeVehicleInOutReply(reply)
	if err != nil {
		return err
	}
	return s.send(client, wireVersion, packet)
}

func (s *Engine) broadcastVehicleInOut(targets []Player, reply protocol.VehicleInOutReply) error {
	packet, err := protocol.EncodeVehicleInOutReply(reply)
	if err != nil {
		return err
	}
	return s.sendVehicleSpatial(targets, reply, packet)
}

func (s *Engine) sendPacketToPlayers(targets []Player, packet protocol.OutboundPacket) error {
	var failures []error
	for _, target := range targets {
		if err := s.send(target.ID, target.WireVersion, packet); err != nil {
			failures = append(failures, fmt.Errorf("player %d: %w", target.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Engine) visibleJoinedPlayersLocked(element protocol.ElementID, except transport.ClientID) []Player {
	result := make([]Player, 0, len(s.players))
	for _, player := range s.players {
		if player.ID != except && s.spatialVisibleLocked(element, player) && s.knownLocked(player.ID, element) {
			result = append(result, clonePlayer(*player))
		}
	}
	return result
}

func vehicleSeatOccupiedLocked(s *Engine, vehicle protocol.ElementID, seat byte) bool {
	for _, player := range s.players {
		if player.OccupiedVehicle == vehicle && player.OccupiedSeat == seat {
			return true
		}
	}
	for _, ped := range s.peds {
		if ped.OccupiedVehicle == vehicle && ped.OccupiedSeat == seat {
			return true
		}
	}
	return false
}

func distance3(a, b protocol.Vector3) float64 {
	x := float64(a.X - b.X)
	y := float64(a.Y - b.Y)
	z := float64(a.Z - b.Z)
	return math.Sqrt(x*x + y*y + z*z)
}
