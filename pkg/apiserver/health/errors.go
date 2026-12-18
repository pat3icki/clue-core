package health

import "errors"

var (
	// ErrInvalidOptions reports an Options value that cannot be served.
	ErrInvalidOptions = errors.New("health: invalid options")
	// ErrInvalidCheck reports a readiness check that cannot be registered.
	ErrInvalidCheck = errors.New("health: invalid check")
)
