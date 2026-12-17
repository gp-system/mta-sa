package engine

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"sync"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/transport"
)

type ServerStartHandler interface{ OnServerStart(Context) error }
type ServerStopHandler interface{ OnServerStop(Context) }
type PlayerJoinHandler interface{ OnPlayerJoin(Context, Player) }
type PlayerSpawnHandler interface{ OnPlayerSpawn(Context, Player) }
type PlayerWastedHandler interface {
	OnPlayerWasted(Context, Player, protocol.PlayerWasted)
}
type PlayerSyncHandler interface{ OnPlayerSync(Context, AcceptedSync) }
type ResourceReadyHandler interface {
	OnResourceReady(Context, Player, resource.Resource)
}
type PlayerCommandHandler interface{ OnPlayerCommand(*CommandEvent) }
type PlayerChatHandler interface{ OnPlayerChat(*PlayerChatEvent) }
type ChatMessageHandler interface{ OnChatMessage(*ChatMessageEvent) }
type UnhandledPacketHandler interface {
	OnUnhandledPacket(Context, Player, transport.Event)
}
type PlayerDisconnectHandler interface {
	OnPlayerDisconnect(Context, Player, protocol.PacketID)
}

type gameplayRegistration struct {
	token   HandlerToken
	handler any
	group   *GroupID
}
type handlerSet struct {
	mu      sync.RWMutex
	server  *Engine
	next    HandlerToken
	items   []any
	started []any
	index   map[string]map[GroupID][]gameplayRegistration
	global  map[string][]gameplayRegistration
}

func handlerKinds(h any) []string {
	var kinds []string
	for _, k := range []struct {
		name string
		ok   bool
	}{
		{"join", implements[PlayerJoinHandler](h)}, {"spawn", implements[PlayerSpawnHandler](h)},
		{"wasted", implements[PlayerWastedHandler](h)}, {"sync", implements[PlayerSyncHandler](h)},
		{"resource", implements[ResourceReadyHandler](h)}, {"command", implements[PlayerCommandHandler](h)},
		{"player-chat", implements[PlayerChatHandler](h)}, {"chat-message", implements[ChatMessageHandler](h)},
		{"packet", implements[UnhandledPacketHandler](h)}, {"disconnect", implements[PlayerDisconnectHandler](h)},
		{"weapon-fire", implements[PlayerWeaponFireHandler](h)},
		{"shutdown", implements[ShutdownHandler](h)}, {"vehicle-start-exit", implements[VehicleStartExitHandler](h)},
		{"pickup", implements[PickupHandler](h)},
	} {
		if k.ok {
			kinds = append(kinds, k.name)
		}
	}
	return kinds
}
func implements[T any](value any) bool  { _, ok := value.(T); return ok }
func (set *handlerSet) add(h any) error { _, err := set.register(h, nil, true); return err }
func (set *handlerSet) register(h any, group *GroupID, lifecycle bool) (HandlerToken, error) {
	if h == nil || (reflect.ValueOf(h).Kind() == reflect.Ptr && reflect.ValueOf(h).IsNil()) {
		return 0, fmt.Errorf("server: nil handler")
	}
	kinds := handlerKinds(h)
	if len(kinds) == 0 && !(lifecycle && (implements[ServerStartHandler](h) || implements[ServerStopHandler](h))) {
		return 0, fmt.Errorf("server: handler implements no supported callback interface")
	}
	set.mu.Lock()
	defer set.mu.Unlock()
	if set.index == nil {
		set.index = make(map[string]map[GroupID][]gameplayRegistration)
		set.global = make(map[string][]gameplayRegistration)
	}
	set.next++
	r := gameplayRegistration{token: set.next, handler: h}
	if group != nil {
		g := *group
		r.group = &g
	}
	for _, kind := range kinds {
		if group == nil {
			set.global[kind] = append(set.global[kind], r)
		} else {
			if set.index[kind] == nil {
				set.index[kind] = make(map[GroupID][]gameplayRegistration)
			}
			set.index[kind][*group] = append(set.index[kind][*group], r)
		}
	}
	if lifecycle {
		set.items = append(set.items, h)
	}
	return r.token, nil
}
func (set *handlerSet) remove(token HandlerToken) bool {
	set.mu.Lock()
	defer set.mu.Unlock()
	found := false
	filter := func(in []gameplayRegistration) []gameplayRegistration {
		out := in[:0]
		for _, r := range in {
			if r.token == token {
				found = true
			} else {
				out = append(out, r)
			}
		}
		return out
	}
	for k, rs := range set.global {
		set.global[k] = filter(rs)
	}
	for _, byGroup := range set.index {
		for g, rs := range byGroup {
			byGroup[g] = filter(rs)
		}
	}
	return found
}
func (set *handlerSet) removeGroup(g GroupID) {
	if set == nil {
		return
	}
	set.mu.Lock()
	defer set.mu.Unlock()
	for _, groups := range set.index {
		delete(groups, g)
	}
}
func (set *handlerSet) snapshot() []any {
	set.mu.RLock()
	defer set.mu.RUnlock()
	return append([]any(nil), set.items...)
}
func (set *handlerSet) matching(kind string, group GroupID) []any {
	path := []GroupID{group}
	if set.server != nil {
		path = set.server.groupPath(group)
	}
	set.mu.RLock()
	rs := append([]gameplayRegistration(nil), set.global[kind]...)
	for _, g := range path {
		rs = append(rs, set.index[kind][g]...)
	}
	set.mu.RUnlock()
	sort.Slice(rs, func(i, j int) bool { return rs[i].token < rs[j].token })
	out := make([]any, len(rs))
	for i, r := range rs {
		out[i] = r.handler
	}
	return out
}

// SubscribeHandler registers gameplay callbacks immediately; lifecycle callbacks
// are exclusively managed by the pre-start RegisterHandler contract.
func (s *Engine) SubscribeHandler(h any, group *GroupID) (HandlerToken, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if group != nil {
		if _, ok := s.groups[*group]; !ok {
			return 0, fmt.Errorf("server: unknown group %d", *group)
		}
	}
	return s.handlers.register(h, group, false)
}
func (s *Engine) UnsubscribeHandler(t HandlerToken) bool { return s.handlers.remove(t) }
func (set *handlerSet) OnServerStart(ctx Context) error {
	items := set.snapshot()
	started := make([]any, 0, len(items))
	for _, item := range items {
		if handler, ok := item.(ServerStartHandler); ok {
			if err := handler.OnServerStart(ctx); err != nil {
				for _, s := range slices.Backward(started) {
					if stop, ok := s.(ServerStopHandler); ok {
						stop.OnServerStop(WithoutCancel(ctx))
					}
				}
				return err
			}
		}
		started = append(started, item)
	}
	set.mu.Lock()
	set.started = started
	set.mu.Unlock()
	return nil
}
func (set *handlerSet) OnServerStop(ctx Context) {
	for _, h := range set.matching("shutdown", DefaultGroup) {
		h.(ShutdownHandler).OnShutdown(ctx)
	}
	set.mu.Lock()
	items := set.started
	set.started = nil
	set.mu.Unlock()
	for _, item := range slices.Backward(items) {
		if h, ok := item.(ServerStopHandler); ok {
			h.OnServerStop(ctx)
		}
	}
}
func (set *handlerSet) OnPlayerJoin(c Context, p Player) {
	for _, v := range set.matching("join", p.GroupID) {
		if h, ok := v.(PlayerJoinHandler); ok {
			h.OnPlayerJoin(c, p)
		}
	}
}
func (set *handlerSet) OnPlayerSpawn(c Context, p Player) {
	for _, v := range set.matching("spawn", p.GroupID) {
		if h, ok := v.(PlayerSpawnHandler); ok {
			h.OnPlayerSpawn(c, p)
		}
	}
}
func (set *handlerSet) OnPlayerWasted(c Context, p Player, e protocol.PlayerWasted) {
	for _, v := range set.matching("wasted", p.GroupID) {
		if h, ok := v.(PlayerWastedHandler); ok {
			h.OnPlayerWasted(c, p, e)
		}
	}
}
func (set *handlerSet) OnPlayerSync(c Context, e AcceptedSync) {
	for _, v := range set.matching("sync", e.Player.GroupID) {
		if h, ok := v.(PlayerSyncHandler); ok {
			h.OnPlayerSync(c, e)
		}
	}
}
func (set *handlerSet) OnResourceReady(c Context, p Player, r resource.Resource) {
	for _, v := range set.matching("resource", p.GroupID) {
		if h, ok := v.(ResourceReadyHandler); ok {
			h.OnResourceReady(c, p, r)
		}
	}
}
func (set *handlerSet) OnPlayerCommand(e *CommandEvent) {
	for _, v := range set.matching("command", e.Player.GroupID) {
		if h, ok := v.(PlayerCommandHandler); ok {
			h.OnPlayerCommand(e)
		}
	}
}
func (set *handlerSet) OnPlayerChat(e *PlayerChatEvent) {
	for _, v := range set.matching("player-chat", e.Player.GroupID) {
		if h, ok := v.(PlayerChatHandler); ok {
			h.OnPlayerChat(e)
		}
	}
}
func (set *handlerSet) OnChatMessage(e *ChatMessageEvent) {
	for _, v := range set.matching("chat-message", e.Player.GroupID) {
		if h, ok := v.(ChatMessageHandler); ok {
			h.OnChatMessage(e)
		}
	}
}
func (set *handlerSet) OnUnhandledPacket(c Context, p Player, e transport.Event) {
	for _, v := range set.matching("packet", p.GroupID) {
		if h, ok := v.(UnhandledPacketHandler); ok {
			h.OnUnhandledPacket(c, p, e)
		}
	}
}
func (set *handlerSet) OnPlayerDisconnect(c Context, p Player, id protocol.PacketID) {
	for _, v := range set.matching("disconnect", p.GroupID) {
		if h, ok := v.(PlayerDisconnectHandler); ok {
			h.OnPlayerDisconnect(c, p, id)
		}
	}
}

func (set *handlerSet) OnPickupHit(e *PickupEvent) {
	for _, h := range set.matching("pickup", e.Pickup.GroupID) {
		h.(PickupHandler).OnPickupHit(e)
	}
}

func (set *handlerSet) OnPickupLeave(e *PickupEvent) {
	for _, h := range set.matching("pickup", e.Pickup.GroupID) {
		h.(PickupHandler).OnPickupLeave(e)
	}
}

func (set *handlerSet) OnPickupUse(e *PickupEvent) {
	for _, h := range set.matching("pickup", e.Pickup.GroupID) {
		h.(PickupHandler).OnPickupUse(e)
	}
}

func (set *handlerSet) OnPickupSpawn(e *PickupEvent) {
	for _, h := range set.matching("pickup", e.Pickup.GroupID) {
		h.(PickupHandler).OnPickupSpawn(e)
	}
}

type ShutdownHandler interface{ OnShutdown(Context) }

type VehicleStartExitEvent struct {
	Context    Context
	Vehicle    Vehicle
	Player     Player
	Seat, Door byte
	Cancelled  bool
}

func (e *VehicleStartExitEvent) Cancel() { e.Cancelled = true }

type VehicleStartExitHandler interface{ OnVehicleStartExit(*VehicleStartExitEvent) }

func (set *handlerSet) OnVehicleStartExit(e *VehicleStartExitEvent) {
	for _, h := range set.matching("vehicle-start-exit", e.Vehicle.GroupID) {
		h.(VehicleStartExitHandler).OnVehicleStartExit(e)
	}
}

func LogEventError(ctx Context, name string, err error) {
	requireContext(ctx).logger.Error("event callback failed", "event", name, "error", err)
}
