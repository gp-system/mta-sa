package event

import "github.com/gp-system/mta-sa/server"

const playerVoiceStopName = "onPlayerVoiceStop"

// OnPlayerVoiceStop returns ErrNotImplemented until the server emits this event.
func OnPlayerVoiceStop(ctx server.Context, fn func(ctx server.Context, source server.Player) error) (HandlerToken, error) {
	return register(ctx, playerVoiceStopName, fn == nil, nil)
}
