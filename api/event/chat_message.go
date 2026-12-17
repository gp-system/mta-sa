package event

import "github.com/gp-system/mta-sa/server"

const chatMessageName = "onChatMessage"

func OnChatMessage(ctx server.Context, fn func(ctx server.Context, source server.Player, e *server.ChatMessageEvent) error) (HandlerToken, error) {
	return register(ctx, chatMessageName, fn == nil, chatMessageHandler(fn))
}

type chatMessageHandler func(ctx server.Context, source server.Player, e *server.ChatMessageEvent) error

func (fn chatMessageHandler) OnChatMessage(e *server.ChatMessageEvent) {
	finish(e.Context, chatMessageName, fn(e.Context, e.Player, e), nil)
}
