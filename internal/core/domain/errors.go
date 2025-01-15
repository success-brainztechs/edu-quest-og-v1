package domain

import "errors"

var (
	ErrInternal     = errors.New("internal error")
	ErrDataNotFound = errors.New("data not found ")
)
