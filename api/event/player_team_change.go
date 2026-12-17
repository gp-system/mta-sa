package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const playerTeamChangeName = "onPlayerTeamChange"

type PlayerTeamChangeEvent struct{ OldTeam, NewTeam protocol.ElementID }

// OnPlayerTeamChange returns ErrNotImplemented until the server emits this event.
func OnPlayerTeamChange(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerTeamChangeEvent) error) (HandlerToken, error) {
	return register(ctx, playerTeamChangeName, fn == nil, nil)
}
