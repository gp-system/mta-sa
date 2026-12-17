package event

import "github.com/gp-system/mta-sa/server"

const playerChatName = "onPlayerChat"

func OnPlayerChat(ctx server.Context, fn func(ctx server.Context, source server.Player, e *server.PlayerChatEvent) error) (HandlerToken, error) {
	return register(ctx, playerChatName, fn == nil, playerChatHandler(fn))
}

type playerChatHandler func(ctx server.Context, source server.Player, e *server.PlayerChatEvent) error

func (fn playerChatHandler) OnPlayerChat(e *server.PlayerChatEvent) {
	finish(e.Context, playerChatName, fn(e.Context, e.Player, e), e.Cancel)
}
