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

	// ErrNilMatch indicates a nil match pointer was passed.
	ErrNilMatch = errors.New("match must not be nil")
	// ErrByeMatch indicates an operation is invalid on an automatic bye match.
	ErrByeMatch = errors.New("cannot report result for a bye match")
	// ErrMatchNotReady indicates a match does not yet have both participants assigned.
	ErrMatchNotReady = errors.New("match does not have both players assigned")
	// ErrNotParticipant indicates the reporting user is not one of the match players.
	ErrNotParticipant = errors.New("reporter is not a participant in this match")
	// ErrInvalidScore indicates a negative score value.
	ErrInvalidScore = errors.New("scores must be non-negative")
	// ErrDrawNotAllowed indicates a tied score in a match format that forbids draws.
	ErrDrawNotAllowed = errors.New("draws are not allowed in this match")
	// ErrAlreadyReported indicates the same player attempted to report a result twice.
	ErrAlreadyReported = errors.New("player has already reported this match")
	// ErrMatchAlreadyConfirmed indicates a mutation attempt on an already confirmed match.
	ErrMatchAlreadyConfirmed = errors.New("match is already confirmed")
	// ErrMatchDisputed indicates a player report attempt on a match awaiting dispute resolution.
	ErrMatchDisputed = errors.New("match is disputed and awaiting resolution")
	// ErrInvalidTransition indicates an invalid match status transition.
	ErrInvalidTransition = errors.New("invalid match state transition")

	// ErrInvalidTournamentID indicates an empty or whitespace-only tournament identifier.
	ErrInvalidTournamentID = errors.New("invalid tournament id")
	// ErrInsufficientPlayers indicates fewer than the minimum required participants.
	ErrInsufficientPlayers = errors.New("at least two players are required")
	// ErrDuplicatePlayer indicates duplicate player identifiers in tournament registration.
	ErrDuplicatePlayer = errors.New("duplicate player id")
	// ErrInvalidGroupCount indicates an invalid number of groups for the participant count.
	ErrInvalidGroupCount = errors.New("invalid group count")
	// ErrMatchNotFound indicates a match identifier could not be located in the bracket.
	ErrMatchNotFound = errors.New("match not found")
	// ErrMatchNotConfirmed indicates an operation requiring a confirmed match was attempted early.
	ErrMatchNotConfirmed = errors.New("match must be confirmed before advancing")
	// ErrNoWinner indicates a confirmed match has no winner to promote.
	ErrNoWinner = errors.New("confirmed match has no winner")
	// ErrSlotConflict indicates the target bracket slot is already occupied by another player.
	ErrSlotConflict = errors.New("target bracket slot is already occupied by a different player")
)
