package radararea

import "github.com/gp-system/mta-sa/server"

type CreateOptions struct {
	X, Y                    float32
	Width, Height           float32
	Red, Green, Blue, Alpha byte
}

func Create(ctx server.Context, opts CreateOptions) error {
	return server.ErrClientCodecNotImplemented{Function: "createRadarArea", Detail: "radar area state and client codec are not implemented yet"}
}
