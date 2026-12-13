// Package input is the public facade for command, key and control state.
package input

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type CommandHandler = server.CommandHandlerFunc
type KeyHandler = server.KeyHandler
type KeyEvent = server.KeyEvent
type CommandEvent = server.CommandEvent
type HandlerToken = server.HandlerToken

func AddCommandHandler(ctx server.Context, command string, handler CommandHandler) HandlerToken {
	return engine.MustFromContext(ctx).Input().AddCommandHandler(command, handler)
}
func RemoveHandler(ctx server.Context, token HandlerToken) bool {
	return engine.MustFromContext(ctx).Input().Remove(token)
}
func CommandHandlers(ctx server.Context, command string) []CommandHandler {
	return engine.MustFromContext(ctx).Input().CommandHandlers(command)
}
func Execute(ctx server.Context, event *CommandEvent) bool {
	return engine.MustFromContext(ctx).Input().Execute(ctx, event)
}
func BindKey(ctx server.Context, player transport.ClientID, key string, handler KeyHandler) HandlerToken {
	return engine.MustFromContext(ctx).Input().BindKey(player, key, handler)
}
func KeyHandlers(ctx server.Context, player transport.ClientID, key string) []KeyHandler {
	return engine.MustFromContext(ctx).Input().KeyHandlers(player, key)
}
func TriggerKey(ctx server.Context, player server.Player, key, state string) bool {
	return engine.MustFromContext(ctx).Input().TriggerKey(ctx, player, key, state)
}
func ToggleControl(ctx server.Context, player transport.ClientID, control string, enabled bool) {
	engine.MustFromContext(ctx).Input().ToggleControl(player, control, enabled)
}
func ToggleAllControls(ctx server.Context, player transport.ClientID, enabled bool) {
	engine.MustFromContext(ctx).Input().ToggleAllControls(player, enabled)
}
func IsControlEnabled(ctx server.Context, player transport.ClientID, control string) bool {
	return engine.MustFromContext(ctx).Input().IsControlEnabled(player, control)
}

// AddDebugScriptCommand registers the opt-in debugscript command. A nil
// authorization callback denies every request.
func AddDebugScriptCommand(ctx server.Context, allow func(*CommandEvent) bool) HandlerToken {
	return AddCommandHandler(ctx, "debugscript", func(e *CommandEvent) {
		e.Handle()
		if allow == nil || !allow(e) {
			return
		}
		arg := e.Command.Arguments
		ctx := e.Context
		if len(arg) != 1 || arg[0] < '0' || arg[0] > '4' {
			_ = engine.MustFromContext(ctx).OutputConsole(e.Player.ID, "debugscript: Syntax is 'debugscript <mode: 0-4>'")
			return
		}
		if err := engine.MustFromContext(ctx).SetPlayerDebugMode(e.Player.ID, int(arg[0]-'0')); err != nil {
			_ = engine.MustFromContext(ctx).OutputConsole(e.Player.ID, "debugscript: Could not change mode")
			return
		}
		_ = engine.MustFromContext(ctx).OutputConsole(e.Player.ID, "debugscript: Mode "+arg+" enabled")
	})
}
