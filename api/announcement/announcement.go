package announcement

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

func SetPlayerValue(ctx server.Context, player transport.ClientID, key, value string) error {
	return engine.MustFromContext(ctx).SetPlayerAnnounceValue(player, key, value)
}

func PlayerValue(ctx server.Context, player transport.ClientID, key string) (string, bool) {
	return engine.MustFromContext(ctx).GetPlayerAnnounceValue(player, key)
}
