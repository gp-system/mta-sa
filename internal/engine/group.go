package engine

import (
	"errors"
	"fmt"
	"sort"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

// GroupID identifies a server-side routing scope, independently of dimensions.
type GroupID uint64

const DefaultGroup GroupID = 0

var ErrGroupNotEmpty = errors.New("server: group has members or children")

type Group struct {
	ID     GroupID
	Parent *GroupID
	Name   string
}
type GroupOptions struct {
	Parent *GroupID
	Name   string
}

func (s *Engine) CreateGroup(o GroupOptions) (Group, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o.Parent != nil {
		if _, ok := s.groups[*o.Parent]; !ok {
			return Group{}, fmt.Errorf("server: unknown parent group %d", *o.Parent)
		}
	}
	s.nextGroup++
	g := Group{ID: s.nextGroup, Name: o.Name}
	if o.Parent != nil {
		p := *o.Parent
		g.Parent = &p
	}
	s.groups[g.ID] = g
	return cloneGroup(g), nil
}
func cloneGroup(g Group) Group {
	if g.Parent != nil {
		p := *g.Parent
		g.Parent = &p
	}
	return g
}
func (s *Engine) Groups() []Group {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Group, 0, len(s.groups))
	for _, g := range s.groups {
		out = append(out, cloneGroup(g))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (s *Engine) Group(id GroupID) (Group, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, ok := s.groups[id]
	return cloneGroup(g), ok
}
func (s *Engine) groupPath(id GroupID) []GroupID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.groupPathLocked(id)
}
func (s *Engine) groupPathLocked(id GroupID) []GroupID {
	var out []GroupID
	for {
		g, ok := s.groups[id]
		if !ok {
			break
		}
		out = append(out, id)
		if g.Parent == nil {
			break
		}
		id = *g.Parent
	}
	return out
}
func (s *Engine) DestroyGroup(id GroupID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == DefaultGroup {
		return fmt.Errorf("server: cannot destroy default group")
	}
	if _, ok := s.groups[id]; !ok {
		return fmt.Errorf("server: unknown group %d", id)
	}
	for _, g := range s.groups {
		if g.Parent != nil && *g.Parent == id {
			return ErrGroupNotEmpty
		}
	}
	for _, p := range s.players {
		if p.GroupID == id {
			return ErrGroupNotEmpty
		}
	}
	for _, g := range s.elementGroups {
		if g == id {
			return ErrGroupNotEmpty
		}
	}
	delete(s.groups, id)
	for _, shares := range s.groupShares {
		delete(shares, id)
	}
	s.handlers.removeGroup(id)
	s.events.removeGroup(id)
	return nil
}
func (s *Engine) ElementGroup(id protocol.ElementID) (GroupID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.elementExistsLocked(id) {
		return 0, false
	}
	return s.elementGroupLocked(id), true
}
func (s *Engine) elementGroupLocked(id protocol.ElementID) GroupID {
	if p := s.playerByElementLocked(id); p != nil {
		return p.GroupID
	}
	return s.elementGroups[id]
}
func (s *Engine) SetElementGroup(id protocol.ElementID, group GroupID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if _, ok := s.groups[group]; !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown group %d", group)
	}
	if id == RootElementID || !s.elementExistsLocked(id) {
		s.mu.Unlock()
		return fmt.Errorf("server: invalid spatial element %d", id)
	}
	if p := s.playerByElementLocked(id); p != nil {
		if validElementRef(p.OccupiedVehicle) && s.elementGroupLocked(p.OccupiedVehicle) != group && !s.groupShares[p.OccupiedVehicle][group] {
			s.mu.Unlock()
			return fmt.Errorf("server: move occupant and vehicle together with MoveMany")
		}
		p.GroupID = group
		p.streamEpoch++
	} else {
		for _, p := range s.players {
			if p.OccupiedVehicle == id && p.GroupID != group && !s.groupShares[id][p.GroupID] {
				s.mu.Unlock()
				return fmt.Errorf("server: move occupied vehicle and occupants together with MoveMany")
			}
		}
		s.setEntityGroupLocked(id, group)
	}
	s.mu.Unlock()
	return s.reconcileStreamsLocked()
}

// ShareElement grants visibility to the exact recipient group, never its descendants.
func (s *Engine) ShareElement(id protocol.ElementID, group GroupID, shared bool) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if _, ok := s.groups[group]; !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown group %d", group)
	}
	if id == RootElementID || !s.elementExistsLocked(id) {
		s.mu.Unlock()
		return fmt.Errorf("server: invalid spatial element %d", id)
	}
	if s.groupShares[id] == nil {
		s.groupShares[id] = make(map[GroupID]bool)
	}
	if shared {
		s.groupShares[id][group] = true
	} else {
		delete(s.groupShares[id], group)
	}
	s.mu.Unlock()
	return s.reconcileStreamsLocked()
}
func (s *Engine) SetOtherPlayersVisible(id transport.ClientID, visible bool) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	p := s.players[id]
	if p == nil {
		s.mu.Unlock()
		return unknownPlayer(id)
	}
	p.HideOtherPlayers = !visible
	s.mu.Unlock()
	return s.reconcileStreamsLocked()
}

// PublicPlayer deliberately contains no spatial or private connection data.
type PublicPlayer struct {
	ID           transport.ClientID
	ConnectionID uint64
	Name         string
	GroupID      GroupID
	Ping         uint32
}

func (s *Engine) PublicPlayers() []PublicPlayer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]PublicPlayer, 0, len(s.players))
	for _, p := range s.players {
		if p.State == StateJoined {
			out = append(out, PublicPlayer{p.ID, p.ConnectionID, p.Nickname, p.GroupID, p.Ping})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// DestroyElement removes an application-owned spatial element. Connections and
// resource roots have separate lifecycles and cannot be destroyed here.
func (s *Engine) DestroyElement(id protocol.ElementID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if id == RootElementID || s.playerByElementLocked(id) != nil || !s.elementExistsLocked(id) {
		s.mu.Unlock()
		return fmt.Errorf("server: element %d is not application-owned", id)
	}
	for _, p := range s.players {
		if p.OccupiedVehicle == id {
			s.mu.Unlock()
			return fmt.Errorf("server: vehicle %d still has occupants", id)
		}
	}
	delete(s.vehicles, id)
	delete(s.pickups, id)
	delete(s.peds, id)
	delete(s.markers, id)
	delete(s.colShapes, id)
	delete(s.objects, id)
	delete(s.elementGroups, id)
	delete(s.groupShares, id)
	delete(s.recipientLimits, id)
	delete(s.elementVisibleTo, id)
	delete(s.elementSyncers, id)
	delete(s.elementData, id)
	delete(s.dataSubscribers, id)
	delete(s.inWater, id)
	for i, p := range s.pickupOrder {
		if p == id {
			s.pickupOrder = append(s.pickupOrder[:i], s.pickupOrder[i+1:]...)
			break
		}
	}
	for _, contacts := range s.pickupContacts {
		delete(contacts, id)
	}
	s.mu.Unlock()
	return s.reconcileStreamsLocked()
}

func (s *Engine) setEntityGroupLocked(id protocol.ElementID, g GroupID) {
	s.elementGroups[id] = g
	if v, ok := s.vehicles[id]; ok {
		v.GroupID = g
		s.vehicles[id] = v
	}
	if p, ok := s.pickups[id]; ok {
		p.GroupID = g
		s.pickups[id] = p
	}
}

// MoveElements changes a set atomically, allowing occupied vehicles to travel
// with their occupants without exposing intermediate membership.
func (s *Engine) MoveElements(ids []protocol.ElementID, g GroupID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if _, ok := s.groups[g]; !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown group %d", g)
	}
	selected := make(map[protocol.ElementID]bool, len(ids))
	for _, id := range ids {
		if id == RootElementID || !s.elementExistsLocked(id) {
			s.mu.Unlock()
			return fmt.Errorf("server: invalid element %d", id)
		}
		selected[id] = true
	}
	nextGroup := func(id protocol.ElementID) GroupID {
		if selected[id] {
			return g
		}
		return s.elementGroupLocked(id)
	}
	for _, p := range s.players {
		if validElementRef(p.OccupiedVehicle) && (selected[p.ElementID] || selected[p.OccupiedVehicle]) && nextGroup(p.ElementID) != nextGroup(p.OccupiedVehicle) && !s.groupShares[p.OccupiedVehicle][nextGroup(p.ElementID)] {
			s.mu.Unlock()
			return fmt.Errorf("server: move must include vehicle dependencies")
		}
	}
	for id := range selected {
		if p := s.playerByElementLocked(id); p != nil {
			p.GroupID = g
			p.streamEpoch++
		} else {
			s.setEntityGroupLocked(id, g)
		}
	}
	s.mu.Unlock()
	return s.reconcileStreamsLocked()
}
