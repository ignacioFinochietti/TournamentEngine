package domain

import "strings"

// ReportResult records a participant's score submission and advances the match
// through scheduled -> reported -> confirmed, or to disputed on conflicting scores.
func ReportResult(m *Match, reporterID string, scoreA, scoreB int) error {
	if err := validateMatchWritable(m); err != nil {
		return err
	}

	switch m.Status {
	case StatusConfirmed:
		return ErrMatchAlreadyConfirmed
	case StatusDisputed:
		return ErrMatchDisputed
	case StatusScheduled, StatusReported:
	default:
		return ErrInvalidTransition
	}

	if reporterID != m.PlayerA && reporterID != m.PlayerB {
		return ErrNotParticipant
	}
	if err := validateMatchScore(m, scoreA, scoreB); err != nil {
		return err
	}

	if m.Status == StatusScheduled {
		m.Status = StatusReported
		m.ReportedBy = reporterID
		m.ReportedScoreA = scoreA
		m.ReportedScoreB = scoreB
		return nil
	}

	if m.ReportedBy == reporterID {
		return ErrAlreadyReported
	}

	if m.ReportedScoreA == scoreA && m.ReportedScoreB == scoreB {
		applyConfirmedScore(m, scoreA, scoreB)
		return nil
	}

	m.Status = StatusDisputed
	m.DisputedBy = reporterID
	m.DisputedScoreA = scoreA
	m.DisputedScoreB = scoreB
	return nil
}

// ResolveDispute transitions a disputed match to confirmed using authoritative organizer scores.
func ResolveDispute(m *Match, scoreA, scoreB int) error {
	if err := validateMatchWritable(m); err != nil {
		return err
	}
	if m.Status != StatusDisputed {
		return ErrInvalidTransition
	}
	if err := validateMatchScore(m, scoreA, scoreB); err != nil {
		return err
	}

	applyConfirmedScore(m, scoreA, scoreB)
	return nil
}

func validateMatchWritable(m *Match) error {
	if m == nil {
		return ErrNilMatch
	}
	if m.IsBye {
		return ErrByeMatch
	}
	if strings.TrimSpace(m.PlayerA) == "" || strings.TrimSpace(m.PlayerB) == "" {
		return ErrMatchNotReady
	}
	return nil
}

func validateMatchScore(m *Match, scoreA, scoreB int) error {
	if scoreA < 0 || scoreB < 0 {
		return ErrInvalidScore
	}
	if !m.AllowDraws && scoreA == scoreB {
		return ErrDrawNotAllowed
	}
	return nil
}

func applyConfirmedScore(m *Match, scoreA, scoreB int) {
	m.Status = StatusConfirmed
	m.ScoreA = scoreA
	m.ScoreB = scoreB
	m.WinnerID = winnerFromScore(m.PlayerA, m.PlayerB, scoreA, scoreB)
}

func winnerFromScore(playerA, playerB string, scoreA, scoreB int) string {
	switch {
	case scoreA > scoreB:
		return playerA
	case scoreB > scoreA:
		return playerB
	default:
		return ""
	}
}
