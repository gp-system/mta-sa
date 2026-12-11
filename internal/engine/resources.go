package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/transport"
)

type ResourceSnapshot struct {
	Name       string
	Files      int
	RunningFor []transport.ClientID
}
type ResourceRefreshResult struct{ Added, Changed, Removed []string }
type ResourceTargetResult struct {
	PlayerID     transport.ClientID
	Err          error
	Acknowledged bool
}

type ResourceOperation struct {
	mu        sync.RWMutex
	done      chan struct{}
	results   []ResourceTargetResult
	remaining int
	once      sync.Once
}

func newResourceOperation(players []transport.ClientID) *ResourceOperation {
	op := &ResourceOperation{done: make(chan struct{}), remaining: len(players)}
	for _, id := range players {
		op.results = append(op.results, ResourceTargetResult{PlayerID: id})
	}
	if len(players) == 0 {
		close(op.done)
	}
	return op
}
func (op *ResourceOperation) Done() <-chan struct{} { return op.done }
func (op *ResourceOperation) Wait(ctx context.Context) error {
	select {
	case <-op.done:
		op.mu.RLock()
		defer op.mu.RUnlock()
		var errs []error
		for _, r := range op.results {
			if r.Err != nil {
				errs = append(errs, fmt.Errorf("player %d: %w", r.PlayerID, r.Err))
			}
		}
		return errors.Join(errs...)
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (op *ResourceOperation) Results() []ResourceTargetResult {
	op.mu.RLock()
	defer op.mu.RUnlock()
	return append([]ResourceTargetResult(nil), op.results...)
}
func (op *ResourceOperation) finish(id transport.ClientID, ack bool, err error) {
	op.mu.Lock()
	for i := range op.results {
		if op.results[i].PlayerID == id && op.results[i].Err == nil && !op.results[i].Acknowledged {
			op.results[i].Err = err
			op.results[i].Acknowledged = ack
			op.remaining--
			break
		}
	}
	done := op.remaining == 0
	op.mu.Unlock()
	if done {
		op.once.Do(func() { close(op.done) })
	}
}

type resourceInstance struct {
	item       resource.Resource
	generation uint32
	ready      bool
	operation  *ResourceOperation
}

func (s *Engine) RefreshResources(ctx context.Context) (ResourceRefreshResult, error) {
	if err := ctx.Err(); err != nil {
		return ResourceRefreshResult{}, err
	}
	if s.resourceDir == "" {
		return ResourceRefreshResult{}, fmt.Errorf("server: no resource directory configured")
	}
	next, err := resource.Load(s.resourceDir)
	if err != nil {
		return ResourceRefreshResult{}, err
	}
	s.mu.RLock()
	old := s.resources
	s.mu.RUnlock()
	result := ResourceRefreshResult{}
	oldMap := map[string]resource.Resource{}
	if old != nil {
		for _, r := range old.Resources() {
			oldMap[r.Name] = r
		}
	}
	newMap := map[string]resource.Resource{}
	for _, r := range next.Resources() {
		newMap[r.Name] = r
		if before, ok := oldMap[r.Name]; !ok {
			result.Added = append(result.Added, r.Name)
		} else if resourceFingerprint(before) != resourceFingerprint(r) {
			result.Changed = append(result.Changed, r.Name)
		}
	}
	for name := range oldMap {
		if _, ok := newMap[name]; !ok {
			result.Removed = append(result.Removed, name)
		}
	}
	sort.Strings(result.Added)
	sort.Strings(result.Changed)
	sort.Strings(result.Removed)
	s.mu.Lock()
	s.resources = next
	s.mu.Unlock()
	return result, nil
}
func resourceFingerprint(r resource.Resource) string {
	r.NetID = 0
	r.StartCounter = 0
	r.RootElementID = 0
	r.DynamicRootElementID = 0
	value, _ := json.Marshal(r.ProtocolResource())
	return string(value)
}
func (s *Engine) Resources() []ResourceSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.resources == nil {
		return nil
	}
	result := make([]ResourceSnapshot, 0, len(s.resources.Resources()))
	for _, r := range s.resources.Resources() {
		snap := ResourceSnapshot{Name: r.Name, Files: len(r.Files)}
		for id, states := range s.resourceStates {
			if states[r.Name] != nil {
				snap.RunningFor = append(snap.RunningFor, id)
			}
		}
		sort.Slice(snap.RunningFor, func(i, j int) bool { return snap.RunningFor[i] < snap.RunningFor[j] })
		result = append(result, snap)
	}
	return result
}

func (s *Engine) StartResource(name string) (*ResourceOperation, error) {
	return s.globalResource(name, true, false)
}
func (s *Engine) StopResource(name string) (*ResourceOperation, error) {
	return s.globalResource(name, false, false)
}
func (s *Engine) RestartResource(name string) (*ResourceOperation, error) {
	return s.globalResource(name, true, true)
}
func (s *Engine) globalResource(name string, want, restart bool) (*ResourceOperation, error) {
	s.mu.Lock()
	if s.resources == nil {
		s.mu.Unlock()
		return nil, fmt.Errorf("server: no resource catalog")
	}
	if _, ok := s.resources.ResourceByName(name); !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("server: unknown resource %q", name)
	}
	s.desiredResources[name] = want
	players := make([]transport.ClientID, 0, len(s.players))
	for id, p := range s.players {
		if p.State == StateJoined {
			players = append(players, id)
		}
	}
	s.mu.Unlock()
	sort.Slice(players, func(i, j int) bool { return players[i] < players[j] })
	op := newResourceOperation(players)
	for _, id := range players {
		s.applyResource(id, name, want, restart, op)
	}
	return op, nil
}
func (s *Engine) StartResourceFor(id transport.ClientID, name string) (*ResourceOperation, error) {
	return s.playerResource(id, name, true, false)
}
func (s *Engine) StopResourceFor(id transport.ClientID, name string) (*ResourceOperation, error) {
	return s.playerResource(id, name, false, false)
}
func (s *Engine) RestartResourceFor(id transport.ClientID, name string) (*ResourceOperation, error) {
	return s.playerResource(id, name, true, true)
}
func (s *Engine) playerResource(id transport.ClientID, name string, want, restart bool) (*ResourceOperation, error) {
	s.mu.Lock()
	if s.players[id] == nil {
		s.mu.Unlock()
		return nil, fmt.Errorf("server: unknown player %d", id)
	}
	if s.resources == nil {
		s.mu.Unlock()
		return nil, fmt.Errorf("server: no resource catalog")
	}
	if _, ok := s.resources.ResourceByName(name); !ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("server: unknown resource %q", name)
	}
	if s.resourceOverrides[id] == nil {
		s.resourceOverrides[id] = map[string]bool{}
	}
	s.resourceOverrides[id][name] = want
	s.mu.Unlock()
	op := newResourceOperation([]transport.ClientID{id})
	s.applyResource(id, name, want, restart, op)
	return op, nil
}

func (s *Engine) applyResource(id transport.ClientID, name string, want, restart bool, op *ResourceOperation) {
	if restart {
		s.stopResourceInstance(id, name, nil)
	}
	if !want {
		s.stopResourceInstance(id, name, op)
		return
	}
	s.startResourceInstance(id, name, op)
}
func (s *Engine) startResourceInstance(id transport.ClientID, name string, op *ResourceOperation) {
	s.mu.Lock()
	player := s.players[id]
	item, found := s.resources.ResourceByName(name)
	if player == nil || !found {
		s.mu.Unlock()
		op.finish(id, false, fmt.Errorf("resource target disappeared"))
		return
	}
	if current := s.resourceStates[id][name]; current != nil && !current.ready {
		s.mu.Unlock()
		op.finish(id, false, fmt.Errorf("resource %q already starting", name))
		return
	}
	if s.resourceStates[id] == nil {
		s.resourceStates[id] = map[string]*resourceInstance{}
	}
	netID := s.resourceNextID[id] + 1
	if netID == 0 {
		s.mu.Unlock()
		op.finish(id, false, fmt.Errorf("resource ID space exhausted"))
		return
	}
	s.resourceNextID[id] = netID
	s.nextWorldElementID += 2
	clone := *item
	clone.NetID = netID
	clone.RootElementID = s.nextWorldElementID - 1
	clone.DynamicRootElementID = s.nextWorldElementID
	s.nextResourceGeneration++
	if s.nextResourceGeneration == 0 {
		s.nextResourceGeneration++
	}
	clone.StartCounter = s.nextResourceGeneration
	instance := &resourceInstance{item: clone, generation: clone.StartCounter, operation: op}
	s.resourceStates[id][name] = instance
	copy := clonePlayer(*player)
	s.mu.Unlock()
	elements := []protocol.DummyElement{{ID: clone.RootElementID, ParentID: RootElementID, TypeName: "resource"}, {ID: clone.DynamicRootElementID, ParentID: clone.RootElementID, Name: "dynamic", TypeName: "map"}}
	packet, err := protocol.EncodeDummyEntitiesForProfile(copy.profile, copy.WireVersion, elements)
	if err == nil {
		err = s.send(id, copy.WireVersion, packet)
	}
	if err == nil {
		packet, err = protocol.EncodeResourceStartForProfile(copy.profile, copy.WireVersion, clone.ProtocolResource(), clone.StartCounter)
	}
	if err == nil {
		err = s.send(id, copy.WireVersion, packet)
	}
	if err != nil {
		s.mu.Lock()
		delete(s.resourceStates[id], name)
		s.mu.Unlock()
		op.finish(id, false, err)
	}
}
func (s *Engine) stopResourceInstance(id transport.ClientID, name string, op *ResourceOperation) {
	s.mu.Lock()
	player := s.players[id]
	instance := s.resourceStates[id][name]
	if instance != nil {
		delete(s.resourceStates[id], name)
	}
	s.mu.Unlock()
	if player == nil {
		if op != nil {
			op.finish(id, false, fmt.Errorf("player disconnected"))
		}
		return
	}
	if instance == nil {
		if op != nil {
			op.finish(id, true, nil)
		}
		return
	}
	err := s.send(id, player.WireVersion, protocol.EncodeResourceStop(instance.item.NetID))
	if err == nil {
		var packet protocol.OutboundPacket
		packet, err = protocol.EncodeEntityRemove([]protocol.ElementID{instance.item.DynamicRootElementID, instance.item.RootElementID})
		if err == nil {
			err = s.send(id, player.WireVersion, packet)
		}
	}
	if instance.operation != nil {
		instance.operation.finish(id, false, fmt.Errorf("resource stopped before acknowledgement"))
	}
	if op != nil {
		op.finish(id, err == nil, err)
	}
}

// RegisterResource adds a fully prepared immutable resource without a directory
// reload. Fingerprinting and disk reads must be done by the caller beforehand.
func (s *Engine) RegisterResource(r resource.Resource) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resources != nil {
		if old, ok := s.resources.ResourceByName(r.Name); ok {
			if resourceFingerprint(*old) == resourceFingerprint(r) {
				return nil
			}
			return fmt.Errorf("server: resource %q already has different content", r.Name)
		}
	}
	next, err := s.resources.WithResource(r)
	if err != nil {
		return err
	}
	s.resources = next
	return nil
}
