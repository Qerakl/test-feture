package recurrence

import "errors"

var (
	ErrNotFound          = errors.New("recurrence rule not found")
	ErrInvalidRecurrence = errors.New("invalid recurrence configuration")
)
