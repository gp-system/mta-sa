// Package event is the public facade for application-neutral server events.
package event

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type Custom = server.CustomEvent
type CustomHandler = server.CustomEventHandler
type HandlerToken = server.HandlerToken
type Latent = server.LatentEvent

func Add(ctx server.Context, name string) bool { return engine.MustFromContext(ctx).Events().Add(name) }
func AddHandler(ctx server.Context, name string, handler CustomHandler) HandlerToken {
	return engine.MustFromContext(ctx).Events().AddHandler(name, handler)
}
func RemoveHandler(ctx server.Context, token HandlerToken) bool {
	return engine.MustFromContext(ctx).Events().RemoveHandler(token)
}
func Handlers(ctx server.Context, name string) []CustomHandler {
	return engine.MustFromContext(ctx).Events().Handlers(name)
}
func Trigger(ctx server.Context, custom *Custom) bool {
	return engine.MustFromContext(ctx).Events().Trigger(ctx, custom)
}
func RegisterLatent(ctx server.Context, player transport.ClientID, name string) server.LatentEvent {
	return engine.MustFromContext(ctx).RegisterLatentEvent(player, name)
}
func CancelLatent(ctx server.Context, handle uint64) bool {
	return engine.MustFromContext(ctx).CancelLatentEvent(handle)
}

// Subscribe attaches gameplay callbacks at runtime. A nil group is global;
// a group selects its own events and those of all descendants.
func Subscribe(ctx server.Context, handler any, group *server.GroupID) (HandlerToken, error) {
	return engine.MustFromContext(ctx).SubscribeHandler(handler, group)
}
func Unsubscribe(ctx server.Context, token HandlerToken) bool {
	return engine.MustFromContext(ctx).UnsubscribeHandler(token)
}
func AddGroupHandler(ctx server.Context, name string, group *server.GroupID, handler CustomHandler) HandlerToken {
	return engine.MustFromContext(ctx).Events().AddGroupHandler(name, group, handler)
}

// TriggerClient sends a typed standard MTA client event. A nil recipient list
// means all joined connections; an empty list means no recipients.
func TriggerClient(ctx server.Context, recipients []transport.ClientID, source protocol.ElementID, name string, args ...protocol.LuaValue) error {
	return engine.MustFromContext(ctx).TriggerClientEvent(recipients, source, name, args)
}

// SendClient is the backwards-compatible root-sourced wrapper.
func SendClient(ctx server.Context, recipients []transport.ClientID, name string, args ...any) error {
	return engine.MustFromContext(ctx).SendClientEvent(recipients, name, args)
}
