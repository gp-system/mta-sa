package output

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type ChatOptions = server.ChatOptions

func Console(ctx server.Context, player transport.ClientID, message string) error {
	return engine.MustFromContext(ctx).OutputConsole(player, message)
}

func Chat(ctx server.Context, player transport.ClientID, opts ChatOptions) error {
	return engine.MustFromContext(ctx).SendChat(player, opts)
}

func BroadcastChat(ctx server.Context, opts ChatOptions) error {
	return engine.MustFromContext(ctx).BroadcastChat(opts)
}
