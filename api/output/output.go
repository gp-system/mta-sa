package output

import (
	"fmt"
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

type DebugOptions = engine.DebugOptions

// DebugString logs a script diagnostic and forwards it to subscribed players.
// The default level is 3 (information).
func DebugString(ctx server.Context, message string, options ...DebugOptions) error {
	var opts DebugOptions
	opts.Level = 3
	if len(options) > 1 {
		return fmt.Errorf("expected at most one DebugOptions")
	}
	if len(options) == 1 {
		opts = options[0]
	}
	return engine.MustFromContext(ctx).OutputDebugString(message, opts)
}
