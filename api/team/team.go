package team

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type CreateOptions struct {
	Name             string
	Red, Green, Blue byte
}

func Create(ctx server.Context, opts CreateOptions) error {
	return server.ErrClientCodecNotImplemented{Function: "createTeam", Detail: "team registry is not implemented yet"}
}

func SetPlayer(ctx server.Context, player transport.ClientID, team protocol.ElementID) error {
	return engine.MustFromContext(ctx).SetPlayerTeam(player, team)
}
