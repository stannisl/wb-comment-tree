package comment

import "errors"

var (
	ErrInvalidInput = errors.New("comment: invalid input")
	ErrNotFound     = errors.New("comment: not found")
)
