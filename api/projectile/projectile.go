package projectile

import "github.com/gp-system/mta-sa/server"

type CreateOptions struct {
	Function string
}

func Create(ctx server.Context, opts CreateOptions) error {
	function := opts.Function
	if function == "" {
		function = "createProjectile"
	}
	return server.ErrClientCodecNotImplemented{Function: function, Detail: "projectile RPC codec is not implemented yet"}
}
