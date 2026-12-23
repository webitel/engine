package fsvar

import (
	"errors"
	"fmt"
)

var (
	ErrName        = errors.New("invalid variable name")
	ErrValue       = errors.New("value contains forbidden characters")
	ErrReserved    = errors.New("reserved variable name")
	ErrDuplicate   = errors.New("duplicate variable name")
	ErrDestination = errors.New("invalid destination")
)

type Error struct {
	Name string
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("fsvar: %.80q: %v", e.Name, e.Err) }
func (e *Error) Unwrap() error { return e.Err }
