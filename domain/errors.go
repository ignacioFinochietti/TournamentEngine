package domain

import "errors"

var (
	// ErrInvalidPlayerID indicates an empty or whitespace-only player identifier.
	ErrInvalidPlayerID = errors.New("invalid player id")
	// ErrSamePlayer indicates two identical player identifiers where distinct players are required.
	ErrSamePlayer = errors.New("players must be distinct")
	// ErrInvalidKFactor indicates a non-positive or non-finite Elo K-factor.
	ErrInvalidKFactor = errors.New("k-factor must be positive")
	// ErrInvalidOutcome indicates an unrecognized match outcome.
	ErrInvalidOutcome = errors.New("invalid match outcome")
)
