package engine

import (
	"sort"
	"strings"
	"sync"
)

// HandlerToken is an opaque registry handle. Tokens are scoped to the
// registry which created them.
type HandlerToken uint64

type CustomEvent struct {
	Context Context
	Name    string
	// Group is explicit event scope; Source is never interpreted for routing.
	Group     *GroupID
	Source    any
	Arguments []any
	Cancelled bool
}

func (event *CustomEvent) Cancel() { event.Cancelled = true }

type CustomEventHandler func(*CustomEvent)

type eventRegistration struct {
	token   HandlerToken
	handler CustomEventHandler
	group   *GroupID
}

// EventRegistry provides application-neutral, ordered custom events.
type EventRegistry struct {
	mu       sync.RWMutex
	server   *Engine
	next     HandlerToken
	declared map[string]struct{}
	handlers map[string][]eventRegistration
	scoped   map[string]map[GroupID][]eventRegistration
}

func newEventRegistry() *EventRegistry {
	return &EventRegistry{scoped: make(map[string]map[GroupID][]eventRegistration), declared: make(map[string]struct{}), handlers: make(map[string][]eventRegistration)}
}

func (registry *EventRegistry) Add(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if _, exists := registry.declared[name]; exists {
		return false
	}
	registry.declared[name] = struct{}{}
	return true
}

func (registry *EventRegistry) AddHandler(name string, handler CustomEventHandler) HandlerToken {
	return registry.AddGroupHandler(name, nil, handler)
}
func (registry *EventRegistry) AddGroupHandler(name string, group *GroupID, handler CustomEventHandler) HandlerToken {
	name = strings.TrimSpace(name)
	if name == "" || handler == nil {
		return 0
	}
	if registry.server != nil {
		registry.server.mu.RLock()
		defer registry.server.mu.RUnlock()
		if group != nil {
			if _, ok := registry.server.groups[*group]; !ok {
				return 0
			}
		}
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.next++
	registry.declared[name] = struct{}{}
	r := eventRegistration{token: registry.next, handler: handler}
	if group == nil {
		registry.handlers[name] = append(registry.handlers[name], r)
	} else {
		g := *group
		r.group = &g
		if registry.scoped[name] == nil {
			registry.scoped[name] = make(map[GroupID][]eventRegistration)
		}
		registry.scoped[name][g] = append(registry.scoped[name][g], r)
	}
	return r.token
}
func (registry *EventRegistry) removeGroup(g GroupID) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	for _, groups := range registry.scoped {
		delete(groups, g)
	}
}
func (registry *EventRegistry) RemoveHandler(token HandlerToken) bool {
	if token == 0 {
		return false
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	for _, groups := range registry.scoped {
		for g, rs := range groups {
			for i, r := range rs {
				if r.token == token {
					groups[g] = append(rs[:i], rs[i+1:]...)
					return true
				}
			}
		}
	}
	for name, registrations := range registry.handlers {
		for index, registration := range registrations {
			if registration.token != token {
				continue
			}
			registry.handlers[name] = append(registrations[:index], registrations[index+1:]...)
			return true
		}
	}
	return false
}

func (registry *EventRegistry) Handlers(name string) []CustomEventHandler {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	registrations := append([]eventRegistration(nil), registry.handlers[strings.TrimSpace(name)]...)
	for _, rs := range registry.scoped[strings.TrimSpace(name)] {
		registrations = append(registrations, rs...)
	}
	sort.Slice(registrations, func(i, j int) bool { return registrations[i].token < registrations[j].token })
	result := make([]CustomEventHandler, 0, len(registrations))
	for _, registration := range registrations {
		result = append(result, registration.handler)
	}
	return result
}

func (registry *EventRegistry) Trigger(ctx Context, event *CustomEvent) bool {
	if event == nil || strings.TrimSpace(event.Name) == "" {
		return false
	}
	var path []GroupID
	if event.Group != nil && registry.server != nil {
		path = registry.server.groupPath(*event.Group)
		if len(path) == 0 {
			return false
		}
	}
	registry.mu.RLock()
	_, declared := registry.declared[event.Name]
	registrations := append([]eventRegistration(nil), registry.handlers[event.Name]...)
	for _, g := range path {
		registrations = append(registrations, registry.scoped[event.Name][g]...)
	}
	registry.mu.RUnlock()
	sort.Slice(registrations, func(i, j int) bool { return registrations[i].token < registrations[j].token })
	if !declared {
		return false
	}
	event.Context = registry.server.newContext(ctx)
	for _, registration := range registrations {
		registration.handler(event)
	}
	return true
}
