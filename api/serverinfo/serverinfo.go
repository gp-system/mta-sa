package serverinfo

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

func Name(ctx server.Context) string { return engine.MustFromContext(ctx).Config().Name }
func Version(ctx server.Context) string {
	return engine.MustFromContext(ctx).Config().Protocol.ServerVersion
}
func HTTPPort(ctx server.Context) uint16             { return engine.MustFromContext(ctx).Config().HTTP.PublicPort }
func VoiceEnabled(ctx server.Context) bool           { return engine.MustFromContext(ctx).Config().Voice.Enabled }
func Profiles(ctx server.Context) []protocol.Profile { return engine.MustFromContext(ctx).Profiles() }
