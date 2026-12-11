package colshape

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

type CircleOptions struct {
	GroupID server.GroupID
	X, Y    float32
	Radius  float32
}

func CreateCircle(ctx server.Context, opts CircleOptions) (server.ColShape, error) {
	return engine.MustFromContext(ctx).CreateColCircle(opts.X, opts.Y, opts.Radius, opts.GroupID)
}

func All(ctx server.Context) []server.ColShape { return engine.MustFromContext(ctx).ColShapes() }

func IsInside(ctx server.Context, element protocol.ElementID, shape server.ColShape) bool {
	return engine.MustFromContext(ctx).IsInsideColShape(element, shape)
}
