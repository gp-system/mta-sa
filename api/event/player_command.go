package event

import "github.com/gp-system/mta-sa/server"

const playerCommandName = "onPlayerCommand"

func OnPlayerCommand(ctx server.Context, fn func(ctx server.Context, source server.Player, e *server.CommandEvent) error) (HandlerToken, error) {
	return register(ctx, playerCommandName, fn == nil, playerCommandHandler(fn))
}

type playerCommandHandler func(ctx server.Context, source server.Player, e *server.CommandEvent) error

func (fn playerCommandHandler) OnPlayerCommand(e *server.CommandEvent) {
	finish(e.Context, playerCommandName, fn(e.Context, e.Player, e), e.Cancel)
}
