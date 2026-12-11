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
