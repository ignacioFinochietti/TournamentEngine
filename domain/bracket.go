package domain

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// DefaultPointsConfig returns standard 3/1/0 league scoring points.
func DefaultPointsConfig() PointsConfig {
	return PointsConfig{
		Win:  3,
		Draw: 1,
		Loss: 0,
	}
}

// GenerateSingleElimination builds a seeded single-elimination bracket.
// When the player count is not a power of two, top seeds receive Round 1 byes
// that are automatically confirmed and promoted into Round 2.
func GenerateSingleElimination(tournamentID string, playerIDs []string) ([]Match, error) {
	if err := validateTournamentInput(tournamentID, playerIDs); err != nil {
		return nil, err
	}

	bracketSize := nextPowerOfTwo(len(playerIDs))
	rounds := int(math.Log2(float64(bracketSize)))
	matches := make([]Match, 0, bracketSize-1)

	roundMatches := bracketSize / 2
	for round := 1; round <= rounds; round++ {
		for pos := 1; pos <= roundMatches; pos++ {
			m := Match{
				ID:           fmt.Sprintf("%s-r%d-m%d", tournamentID, round, pos),
				TournamentID: tournamentID,
				Round:        round,
				Position:     pos,
				AllowDraws:   false,
				Status:       StatusScheduled,
			}
			if round < rounds {
				nextPos := (pos-1)/2 + 1
				m.NextMatchID = fmt.Sprintf("%s-r%d-m%d", tournamentID, round+1, nextPos)
				if pos%2 == 1 {
					m.NextMatchSlot = SlotA
				} else {
					m.NextMatchSlot = SlotB
				}
			}
			matches = append(matches, m)
		}
		roundMatches /= 2
	}

	seeds := seededOrder(bracketSize)
	firstRoundCount := bracketSize / 2
	for i := range firstRoundCount {
		playerA := playerAtSeed(seeds[2*i], playerIDs)
		playerB := playerAtSeed(seeds[2*i+1], playerIDs)
		if playerA == "" && playerB != "" {
			playerA, playerB = playerB, ""
		}

		matches[i].PlayerA = playerA
		matches[i].PlayerB = playerB
		if playerB == "" {
			matches[i].IsBye = true
			matches[i].Status = StatusConfirmed
			matches[i].WinnerID = playerA
			if _, err := AdvanceWinner(matches, matches[i].ID); err != nil {
				return nil, err
			}
		}
	}

	return matches, nil
}

// AdvanceWinner promotes the winner of a confirmed bracket match into its next-round slot.
// For a final match (empty NextMatchID), it returns (nil, nil). Calling it repeatedly
// for the same confirmed winner is idempotent.
func AdvanceWinner(matches []Match, confirmedMatchID string) (*Match, error) {
	src := findMatch(matches, confirmedMatchID)
	if src == nil {
		return nil, ErrMatchNotFound
	}
	if src.Status != StatusConfirmed {
		return nil, ErrMatchNotConfirmed
	}
	if strings.TrimSpace(src.WinnerID) == "" {
		return nil, ErrNoWinner
	}
	if src.NextMatchID == "" {
		return nil, nil
	}

	dst := findMatch(matches, src.NextMatchID)
	if dst == nil {
		return nil, ErrMatchNotFound
	}

	if err := assignSlot(dst, src.NextMatchSlot, src.WinnerID); err != nil {
		return nil, err
	}
	return dst, nil
}

// GenerateLeague builds a single round-robin schedule where every player meets
// every other player once and draws are permitted.
func GenerateLeague(tournamentID string, playerIDs []string) ([]Match, error) {
	if err := validateTournamentInput(tournamentID, playerIDs); err != nil {
		return nil, err
	}
	return generateRoundRobin(tournamentID, "", playerIDs), nil
}

// GenerateGroups distributes seeded players across balanced groups using snake
// seeding and generates a round-robin schedule inside each group.
func GenerateGroups(tournamentID string, playerIDs []string, numGroups int) ([]Match, error) {
	if err := validateTournamentInput(tournamentID, playerIDs); err != nil {
		return nil, err
	}
	if numGroups <= 0 || len(playerIDs) < numGroups*2 {
		return nil, ErrInvalidGroupCount
	}

	buckets := make([][]string, numGroups)
	for i, p := range playerIDs {
		row := i / numGroups
		col := i % numGroups
		if row%2 == 1 {
			col = numGroups - 1 - col
		}
		buckets[col] = append(buckets[col], p)
	}

	var matches []Match
	for g, groupPlayers := range buckets {
		label := groupLabel(g, numGroups)
		matches = append(matches, generateRoundRobin(tournamentID, label, groupPlayers)...)
	}
	return matches, nil
}

// LeagueStandings aggregates confirmed non-bye matches into a deterministically
// sorted table ordered by points, score difference, score for, and player ID.
func LeagueStandings(playerIDs []string, matches []Match, cfg PointsConfig) []Standing {
	byPlayer := make(map[string]*Standing, len(playerIDs))
	ensurePlayer := func(id, group string) *Standing {
		st, ok := byPlayer[id]
		if !ok {
			st = &Standing{PlayerID: id, Group: group}
			byPlayer[id] = st
		} else if st.Group == "" && group != "" {
			st.Group = group
		}
		return st
	}

	for _, id := range playerIDs {
		if strings.TrimSpace(id) != "" {
			ensurePlayer(id, "")
		}
	}

	for _, m := range matches {
		if m.Status != StatusConfirmed || m.IsBye {
			continue
		}
		if strings.TrimSpace(m.PlayerA) == "" || strings.TrimSpace(m.PlayerB) == "" {
			continue
		}
		stA := ensurePlayer(m.PlayerA, m.Group)
		stB := ensurePlayer(m.PlayerB, m.Group)

		stA.Played++
		stB.Played++
		stA.ScoreFor += m.ScoreA
		stA.ScoreAgainst += m.ScoreB
		stB.ScoreFor += m.ScoreB
		stB.ScoreAgainst += m.ScoreA

		switch {
		case m.ScoreA > m.ScoreB:
			stA.Wins++
			stA.Points += cfg.Win
			stB.Losses++
			stB.Points += cfg.Loss
		case m.ScoreB > m.ScoreA:
			stB.Wins++
			stB.Points += cfg.Win
			stA.Losses++
			stA.Points += cfg.Loss
		default:
			stA.Draws++
			stB.Draws++
			stA.Points += cfg.Draw
			stB.Points += cfg.Draw
		}
	}

	standings := make([]Standing, 0, len(byPlayer))
	for _, st := range byPlayer {
		st.ScoreDiff = st.ScoreFor - st.ScoreAgainst
		standings = append(standings, *st)
	}

	slices.SortFunc(standings, func(a, b Standing) int {
		if c := cmp.Compare(b.Points, a.Points); c != 0 {
			return c
		}
		if c := cmp.Compare(b.ScoreDiff, a.ScoreDiff); c != 0 {
			return c
		}
		if c := cmp.Compare(b.ScoreFor, a.ScoreFor); c != 0 {
			return c
		}
		return cmp.Compare(a.PlayerID, b.PlayerID)
	})

	return standings
}

func validateTournamentInput(tournamentID string, playerIDs []string) error {
	if strings.TrimSpace(tournamentID) == "" {
		return ErrInvalidTournamentID
	}
	if len(playerIDs) < 2 {
		return ErrInsufficientPlayers
	}
	seen := make(map[string]struct{}, len(playerIDs))
	for _, id := range playerIDs {
		if strings.TrimSpace(id) == "" {
			return ErrInvalidPlayerID
		}
		if _, dup := seen[id]; dup {
			return ErrDuplicatePlayer
		}
		seen[id] = struct{}{}
	}
	return nil
}

func generateRoundRobin(tournamentID, group string, playerIDs []string) []Match {
	ring := make([]string, len(playerIDs))
	copy(ring, playerIDs)
	if len(ring)%2 == 1 {
		ring = append(ring, "")
	}

	n := len(ring)
	rounds := n - 1
	matches := make([]Match, 0, len(playerIDs)*(len(playerIDs)-1)/2)

	for round := 1; round <= rounds; round++ {
		pos := 0
		for i := range n / 2 {
			a, b := ring[i], ring[n-1-i]
			if a == "" || b == "" {
				continue
			}
			pos++
			if i == 0 && round%2 == 0 {
				a, b = b, a
			}
			id := fmt.Sprintf("%s-r%d-m%d", tournamentID, round, pos)
			if group != "" {
				id = fmt.Sprintf("%s-g%s-r%d-m%d", tournamentID, group, round, pos)
			}
			matches = append(matches, Match{
				ID:           id,
				TournamentID: tournamentID,
				Group:        group,
				Round:        round,
				Position:     pos,
				PlayerA:      a,
				PlayerB:      b,
				AllowDraws:   true,
				Status:       StatusScheduled,
			})
		}

		// Rotate ring[1:] clockwise by one position while keeping ring[0] anchored.
		last := ring[n-1]
		copy(ring[2:], ring[1:n-1])
		ring[1] = last
	}

	return matches
}

func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}

func seededOrder(size int) []int {
	seeds := []int{1}
	for len(seeds) < size {
		nextLen := len(seeds) * 2
		next := make([]int, 0, nextLen)
		for _, s := range seeds {
			next = append(next, s, nextLen+1-s)
		}
		seeds = next
	}
	return seeds
}

func playerAtSeed(seed int, playerIDs []string) string {
	if seed < 1 || seed > len(playerIDs) {
		return ""
	}
	return playerIDs[seed-1]
}

func groupLabel(index, total int) string {
	if total <= 26 {
		return string(rune('A' + index))
	}
	return fmt.Sprintf("G%d", index+1)
}

func findMatch(matches []Match, id string) *Match {
	for i := range matches {
		if matches[i].ID == id {
			return &matches[i]
		}
	}
	return nil
}

func assignSlot(dst *Match, slot Slot, playerID string) error {
	var target *string
	switch slot {
	case SlotA:
		target = &dst.PlayerA
	case SlotB:
		target = &dst.PlayerB
	default:
		return ErrInvalidTransition
	}

	if *target != "" && *target != playerID {
		return ErrSlotConflict
	}
	*target = playerID
	return nil
}
