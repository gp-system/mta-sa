package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const shutdownName = "onShutdown"

func OnShutdown(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID) error) (HandlerToken, error) {
	return register(ctx, shutdownName, fn == nil, shutdownHandler(fn))
}

type shutdownHandler func(ctx server.Context, source protocol.ElementID) error

func (fn shutdownHandler) OnShutdown(ctx server.Context) {
	finish(ctx, shutdownName, fn(ctx, server.RootElementID), nil)
}
