package rpcerr

import (
	"connectrpc.com/connect"
)

// The refusals of the packages that import no transport.

// Invalid is err as `invalid_argument`.
func Invalid(err error) error { return connect.NewError(connect.CodeInvalidArgument, err) }
