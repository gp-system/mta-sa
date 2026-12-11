package camera

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type FadeOptions = server.FadeOptions

func SetTarget(ctx server.Context, player transport.ClientID, target protocol.ElementID) error {
	return engine.MustFromContext(ctx).SetCameraTarget(player, target)
}

func FadeIn(ctx server.Context, player transport.ClientID, opts FadeOptions) error {
	return engine.MustFromContext(ctx).FadeCameraIn(player, opts)
}
