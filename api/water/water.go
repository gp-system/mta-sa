package water

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

func SetElementInWater(ctx server.Context, element protocol.ElementID, inWater bool) error {
	return engine.MustFromContext(ctx).SetElementInWater(element, inWater)
}

func IsElementInWater(ctx server.Context, element protocol.ElementID) bool {
	return engine.MustFromContext(ctx).IsElementInWater(element)
}
