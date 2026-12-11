package blip

import "github.com/gp-system/mta-sa/server"

type CreateOptions struct {
	X, Y, Z                 float32
	Icon                    byte
	Size                    byte
	Red, Green, Blue, Alpha byte
}

func Create(ctx server.Context, opts CreateOptions) error {
	return server.ErrClientCodecNotImplemented{Function: "createBlip", Detail: "blip state and client codec are not implemented yet"}
}
