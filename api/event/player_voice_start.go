package event

import "github.com/gp-system/mta-sa/server"

const playerVoiceStartName = "onPlayerVoiceStart"

// OnPlayerVoiceStart returns ErrNotImplemented until the server emits this event.
func OnPlayerVoiceStart(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerVoiceStartName, fn == nil, nil)
}
