package engine

import (
	"strings"
	"sync"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type CommandEvent struct {
	Context   Context
	Player    Player
	Command   protocol.Command
	Cancelled bool
	Handled   bool
}

func (event *CommandEvent) Cancel() { event.Cancelled = true }
func (event *CommandEvent) Handle() { event.Handled = true }

type CommandHandler interface {
	Command() string
	HandleCommand(*CommandEvent)
}

// CommandHandlerFunc adapts the traditional command-name plus function form
// used by InputRegistry to the public runtime command interface.
type CommandHandlerFunc func(*CommandEvent)

func (handler CommandHandlerFunc) HandleCommand(event *CommandEvent) { handler(event) }

type KeyEvent struct {
	Context Context
	Player  Player
	Key     string
	State   string
}
type KeyHandler func(*KeyEvent)

type commandRegistration struct {
	token   HandlerToken
	handler CommandHandlerFunc
}
type keyRegistration struct {
	token   HandlerToken
	handler KeyHandler
}

type InputRegistry struct {
	mu          sync.RWMutex
	server      *Engine
	next        HandlerToken
	commands    map[string][]commandRegistration
	keys        map[transport.ClientID]map[string][]keyRegistration
	controls    map[transport.ClientID]map[string]bool
	allControls map[transport.ClientID]bool
}

func newInputRegistry() *InputRegistry {
	return &InputRegistry{commands: make(map[string][]commandRegistration), keys: make(map[transport.ClientID]map[string][]keyRegistration), controls: make(map[transport.ClientID]map[string]bool), allControls: make(map[transport.ClientID]bool)}
}

func (registry *InputRegistry) AddCommandHandler(command string, handler CommandHandlerFunc) HandlerToken {
	command = strings.ToLower(strings.TrimSpace(command))
	if command == "" || handler == nil {
		return 0
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.next++
	registry.commands[command] = append(registry.commands[command], commandRegistration{registry.next, handler})
	return registry.next
}

func (registry *InputRegistry) CommandHandlers(command string) []CommandHandlerFunc {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	items := registry.commands[strings.ToLower(strings.TrimSpace(command))]
	result := make([]CommandHandlerFunc, 0, len(items))
	for _, item := range items {
		result = append(result, item.handler)
	}
	return result
}

func (registry *InputRegistry) Execute(ctx Context, event *CommandEvent) bool {
	if event == nil {
		return false
	}
	event.Context = registry.server.newContext(ctx)
	handlers := registry.CommandHandlers(event.Command.Name)
	for _, handler := range handlers {
		handler(event)
	}
	return len(handlers) != 0
}

func (registry *InputRegistry) BindKey(player transport.ClientID, key string, handler KeyHandler) HandlerToken {
	key = strings.ToLower(strings.TrimSpace(key))
	if key == "" || handler == nil {
		return 0
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.next++
	if registry.keys[player] == nil {
		registry.keys[player] = make(map[string][]keyRegistration)
	}
	registry.keys[player][key] = append(registry.keys[player][key], keyRegistration{registry.next, handler})
	return registry.next
}

func (registry *InputRegistry) Remove(token HandlerToken) bool {
	if token == 0 {
		return false
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	for command, items := range registry.commands {
		for i, item := range items {
			if item.token == token {
				registry.commands[command] = append(items[:i], items[i+1:]...)
				return true
			}
		}
	}
	for _, keys := range registry.keys {
		for key, items := range keys {
			for i, item := range items {
				if item.token == token {
					keys[key] = append(items[:i], items[i+1:]...)
					return true
				}
			}
		}
	}
	return false
}

func (registry *InputRegistry) KeyHandlers(player transport.ClientID, key string) []KeyHandler {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	items := registry.keys[player][strings.ToLower(strings.TrimSpace(key))]
	result := make([]KeyHandler, 0, len(items))
	for _, item := range items {
		result = append(result, item.handler)
	}
	return result
}

func (registry *InputRegistry) TriggerKey(ctx Context, player Player, key, state string) bool {
	handlers := registry.KeyHandlers(player.ID, key)
	for _, handler := range handlers {
		handler(&KeyEvent{Context: registry.server.newContext(ctx), Player: clonePlayer(player), Key: key, State: state})
	}
	return len(handlers) != 0
}

func (registry *InputRegistry) ToggleControl(player transport.ClientID, control string, enabled bool) {
	control = strings.ToLower(strings.TrimSpace(control))
	if control == "" {
		return
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if registry.controls[player] == nil {
		registry.controls[player] = make(map[string]bool)
	}
	registry.controls[player][control] = enabled
}
func (registry *InputRegistry) ToggleAllControls(player transport.ClientID, enabled bool) {
	registry.mu.Lock()
	registry.allControls[player] = enabled
	registry.mu.Unlock()
}
func (registry *InputRegistry) IsControlEnabled(player transport.ClientID, control string) bool {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	if enabled, found := registry.controls[player][strings.ToLower(strings.TrimSpace(control))]; found {
		return enabled
	}
	enabled, found := registry.allControls[player]
	return !found || enabled
}
func (registry *InputRegistry) cleanup(player transport.ClientID) {
	registry.mu.Lock()
	delete(registry.keys, player)
	delete(registry.controls, player)
	delete(registry.allControls, player)
	registry.mu.Unlock()
}
