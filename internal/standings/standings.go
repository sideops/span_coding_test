package standings

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
)

// Match is one fixture result in the input dataset.
type Match struct {
	Season    int
	Division  string
	Home      string
	Away      string
	HomeGoals int
	AwayGoals int
}

// TableRow stores one team in the output standings table.
type TableRow struct {
	Position     int
	Team         string
	Played       int
	Won          int
	Drawn        int
	Lost         int
	GoalsFor     int
	GoalsAgainst int
	GoalAverage  float64
	Points       int
}

// ParseMatches reads match rows from csv data.
func ParseMatches(r io.Reader) ([]Match, error) {
	cr := csv.NewReader(r)
	header, err := cr.Read()
	if err != nil {
		return nil, err
	}

	idx := make(map[string]int, len(header))
	for i, h := range header {
		idx[h] = i
	}

	required := []string{"Season", "home", "visitor", "hgoal", "vgoal", "division"}
	for _, field := range required {
		if _, ok := idx[field]; !ok {
			return nil, fmt.Errorf("missing required csv column %q", field)
		}
	}

	var matches []Match
	line := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row %d: %w", line+1, err)
		}
		line++

		season, err := strconv.Atoi(rec[idx["Season"]])
		if err != nil {
			return nil, fmt.Errorf("row %d: parse Season: %w", line, err)
		}
		hg, err := strconv.Atoi(rec[idx["hgoal"]])
		if err != nil {
			return nil, fmt.Errorf("row %d: parse hgoal: %w", line, err)
		}
		ag, err := strconv.Atoi(rec[idx["vgoal"]])
		if err != nil {
			return nil, fmt.Errorf("row %d: parse vgoal: %w", line, err)
		}

		matches = append(matches, Match{
			Season:    season,
			Division:  rec[idx["division"]],
			Home:      rec[idx["home"]],
			Away:      rec[idx["visitor"]],
			HomeGoals: hg,
			AwayGoals: ag,
		})
	}

	return matches, nil
}

// FilterMatches keeps only the target season and division.
func FilterMatches(matches []Match, season, division int) []Match {
	out := make([]Match, 0, len(matches))
	divisionValue := strconv.Itoa(division)
	for _, m := range matches {
		if m.Season == season && m.Division == divisionValue {
			out = append(out, m)
		}
	}
	return out
}

// SelectFirstNMatchesPerTeam keeps fixtures while both teams are still below N played games.
func SelectFirstNMatchesPerTeam(matches []Match, n int) []Match {
	if n <= 0 {
		return nil
	}
	played := map[string]int{}
	selected := make([]Match, 0, len(matches))
	for _, m := range matches {
		if played[m.Home] >= n || played[m.Away] >= n {
			continue
		}
		selected = append(selected, m)
		played[m.Home]++
		played[m.Away]++
	}
	return selected
}

type teamStats struct {
	played int
	won    int
	drawn  int
	lost   int
	gf     int
	ga     int
	points int
}

// BuildTable computes standings with 1974/75 First Division rules.
func BuildTable(matches []Match) []TableRow {
	stats := map[string]*teamStats{}
	get := func(team string) *teamStats {
		ts, ok := stats[team]
		if !ok {
			ts = &teamStats{}
			stats[team] = ts
		}
		return ts
	}

	for _, m := range matches {
		home := get(m.Home)
		away := get(m.Away)

		home.played++
		away.played++
		home.gf += m.HomeGoals
		home.ga += m.AwayGoals
		away.gf += m.AwayGoals
		away.ga += m.HomeGoals

		switch {
		case m.HomeGoals > m.AwayGoals:
			home.won++
			home.points += 2
			away.lost++
		case m.HomeGoals < m.AwayGoals:
			away.won++
			away.points += 2
			home.lost++
		default:
			home.drawn++
			away.drawn++
			home.points++
			away.points++
		}
	}

	rows := make([]TableRow, 0, len(stats))
	for team, s := range stats {
		rows = append(rows, TableRow{
			Team:         team,
			Played:       s.played,
			Won:          s.won,
			Drawn:        s.drawn,
			Lost:         s.lost,
			GoalsFor:     s.gf,
			GoalsAgainst: s.ga,
			GoalAverage:  goalAverage(s.gf, s.ga),
			Points:       s.points,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Points != b.Points {
			return a.Points > b.Points
		}
		if a.GoalAverage != b.GoalAverage {
			return a.GoalAverage > b.GoalAverage
		}
		if a.GoalsFor != b.GoalsFor {
			return a.GoalsFor > b.GoalsFor
		}
		return a.Team < b.Team
	})

	for i := range rows {
		rows[i].Position = i + 1
	}
	return rows
}

// WriteTableCSV writes standings rows as csv to stdout-compatible writer.
func WriteTableCSV(w io.Writer, rows []TableRow) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"position", "team", "played", "won", "drawn", "lost", "goals_for", "goals_against", "goal_average", "points"}); err != nil {
		return err
	}
	for _, r := range rows {
		rec := []string{
			strconv.Itoa(r.Position),
			r.Team,
			strconv.Itoa(r.Played),
			strconv.Itoa(r.Won),
			strconv.Itoa(r.Drawn),
			strconv.Itoa(r.Lost),
			strconv.Itoa(r.GoalsFor),
			strconv.Itoa(r.GoalsAgainst),
			fmt.Sprintf("%.3f", r.GoalAverage),
			strconv.Itoa(r.Points),
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func goalAverage(gf, ga int) float64 {
	if ga == 0 {
		if gf == 0 {
			return 0
		}
		return 1e12
	}
	return float64(gf) / float64(ga)
}
