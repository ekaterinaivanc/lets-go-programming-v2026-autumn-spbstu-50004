package conveyer

import "errors"

const Undefined = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer is stopped")
)
