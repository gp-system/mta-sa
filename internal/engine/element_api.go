package engine

import (
	"fmt"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

func (s *Engine) AddElementDataSubscriber(element protocol.ElementID, key string, player transport.ClientID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.elementExistsLocked(element) {
		return fmt.Errorf("server: unknown element %d", element)
	}
	if s.players[player] == nil {
		return unknownPlayer(player)
	}
	if s.dataSubscribers[element] == nil {
		s.dataSubscribers[element] = make(map[string]map[transport.ClientID]struct{})
	}
	if s.dataSubscribers[element][key] == nil {
		s.dataSubscribers[element][key] = make(map[transport.ClientID]struct{})
	}
	s.dataSubscribers[element][key][player] = struct{}{}
	return nil
}

func (s *Engine) RemoveElementDataSubscriber(element protocol.ElementID, key string, player transport.ClientID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	byKey := s.dataSubscribers[element]
	if byKey == nil || byKey[key] == nil {
		return false
	}
	if _, found := byKey[key][player]; !found {
		return false
	}
	delete(byKey[key], player)
	if len(byKey[key]) == 0 {
		delete(byKey, key)
	}
	if len(byKey) == 0 {
		delete(s.dataSubscribers, element)
	}
	return true
}

func (s *Engine) HasElementDataSubscriber(element protocol.ElementID, key string, player transport.ClientID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byKey := s.dataSubscribers[element]
	return byKey != nil && byKey[key] != nil && containsClient(byKey[key], player)
}

func (s *Engine) SetElementVisibleTo(element protocol.ElementID, player transport.ClientID, visible bool) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if !s.elementExistsLocked(element) {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown element %d", element)
	}
	if s.players[player] == nil {
		s.mu.Unlock()
		return unknownPlayer(player)
	}
	if s.elementVisibleTo[element] == nil {
		s.elementVisibleTo[element] = make(map[transport.ClientID]bool)
	}
	s.elementVisibleTo[element][player] = visible
	s.mu.Unlock()
	return s.reconcileStreamsLocked()
}
func (s *Engine) ClearElementVisibleTo(element protocol.ElementID) {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	delete(s.elementVisibleTo, element)
	s.mu.Unlock()
	if err := s.reconcileStreamsLocked(); err != nil {
		s.logger.Warn("visibility reconciliation failed", "error", err)
	}
}

func (s *Engine) IsElementVisibleTo(element protocol.ElementID, player transport.ClientID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	visibility := s.elementVisibleTo[element]
	if visibility == nil {
		return true
	}
	visible, found := visibility[player]
	return !found || visible
}

func (s *Engine) SetElementSyncer(element protocol.ElementID, player transport.ClientID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.elementExistsLocked(element) {
		return fmt.Errorf("server: unknown element %d", element)
	}
	if s.players[player] == nil {
		return unknownPlayer(player)
	}
	s.elementSyncers[element] = player
	return nil
}

func (s *Engine) GetElementSyncer(element protocol.ElementID) (transport.ClientID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	syncer, found := s.elementSyncers[element]
	return syncer, found
}

func (s *Engine) GetElementZoneName(element protocol.ElementID) (string, bool) {
	position, found := s.ElementPosition(element)
	if !found {
		return "", false
	}
	return ZoneName(position), true
}

func (s *Engine) CloneElement(element protocol.ElementID) (protocol.ElementID, error) {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	id, err := s.cloneElement(element)
	if err != nil {
		return 0, err
	}
	return id, s.reconcileStreamsLocked()
}

func (s *Engine) cloneElement(element protocol.ElementID) (protocol.ElementID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.allocateWorldElementIDLocked()
	if err != nil {
		return 0, err
	}
	if vehicle, found := s.vehicles[element]; found {
		vehicle.ID = id
		s.vehicles[id] = vehicle
		s.setEntityGroupLocked(id, s.elementGroupLocked(element))
		return id, nil
	}
	if ped, found := s.peds[element]; found {
		ped.ID = id
		s.peds[id] = ped
		s.setEntityGroupLocked(id, s.elementGroupLocked(element))
		return id, nil
	}
	if pickup, found := s.pickups[element]; found {
		pickup.ID = id
		s.pickups[id] = pickup
		s.pickupOrder = append(s.pickupOrder, id)
		s.setEntityGroupLocked(id, s.elementGroupLocked(element))
		return id, nil
	}
	if marker, found := s.markers[element]; found {
		marker.ID = id
		s.markers[id] = marker
		s.setEntityGroupLocked(id, s.elementGroupLocked(element))
		return id, nil
	}
	if shape, found := s.colShapes[element]; found {
		shape.ID = id
		s.colShapes[id] = shape
		s.setEntityGroupLocked(id, s.elementGroupLocked(element))
		return id, nil
	}
	return 0, fmt.Errorf("server: element %d cannot be cloned", element)
}

func ZoneName(position protocol.Vector3) string {
	if position.X > -3000 && position.X < -850 && position.Y > -3000 && position.Y < 500 {
		return "Los Santos"
	}
	if position.X > -3000 && position.X < -850 && position.Y >= 500 {
		return "San Fierro"
	}
	if position.X >= -850 && position.Y > 500 {
		return "Las Venturas"
	}
	return "San Andreas"
}

func containsClient(values map[transport.ClientID]struct{}, id transport.ClientID) bool {
	_, found := values[id]
	return found
}
