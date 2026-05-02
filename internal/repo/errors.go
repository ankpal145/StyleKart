package repo

import "errors"

// ErrNotFound is returned when a row is missing — compare with errors.Is.
var ErrNotFound = errors.New("entity not found")
