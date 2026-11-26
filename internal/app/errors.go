package app

import "errors"

var (
	// ErrNotFound indicates a requested entity does not exist.
	ErrNotFound = errors.New("resource not found")
	// ErrConflict indicates a uniqueness or state conflict such as a duplicate handle.
	ErrConflict = errors.New("resource conflict")
	// ErrInvalidInput indicates malformed or missing request parameters.
	ErrInvalidInput = errors.New("invalid input")
)
