package vehicle

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type CreateOptions = server.VehicleOptions

func Model(ctx server.Context, id protocol.ElementID) (uint16, bool) {
	return engine.MustFromContext(ctx).GetVehicleModel(id)
}

func Create(ctx server.Context, opts CreateOptions) (server.Vehicle, error) {
	return engine.MustFromContext(ctx).CreateVehicleFor(nil, opts)
}

// AddNitro installs the race 10x upgrade (1010), retaining it for late viewers.
func AddNitro(ctx server.Context, id protocol.ElementID) error {
	return engine.MustFromContext(ctx).AddVehicleNitro(id)
}

func Repair(ctx server.Context, id protocol.ElementID) error {
	return engine.MustFromContext(ctx).RepairVehicle(id)
}

func SetModel(ctx server.Context, id protocol.ElementID, model uint16) error {
	return engine.MustFromContext(ctx).SetVehicleModel(id, model)
}

func CreateFor(ctx server.Context, recipients []transport.ClientID, opts CreateOptions) (server.Vehicle, error) {
	return engine.MustFromContext(ctx).CreateVehicleFor(recipients, opts)
}
