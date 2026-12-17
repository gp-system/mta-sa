package event

import (
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const playerResourceStartName = "onPlayerResourceStart"

type PlayerResourceStartEvent struct{ Resource resource.Resource }

func OnPlayerResourceStart(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerResourceStartEvent) error) (HandlerToken, error) {
	return register(ctx, playerResourceStartName, fn == nil, playerResourceStartHandler(fn))
}

type playerResourceStartHandler func(ctx server.Context, source server.Player, e *PlayerResourceStartEvent) error

func (fn playerResourceStartHandler) OnResourceReady(ctx server.Context, p server.Player, r resource.Resource) {
	finish(ctx, playerResourceStartName, fn(ctx, p, &PlayerResourceStartEvent{Resource: r}), nil)
}
