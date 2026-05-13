package standings

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseMatches(t *testing.T) {
	input := `Date,Season,home,visitor,FT,hgoal,vgoal,division,tier,totgoal,goaldif,result
1974-08-17,1974,Team A,Team B,2-1,2,1,1,1,3,1,H
1974-08-17,1974,Team C,Team D,0-0,0,0,1,1,0,0,D
`

	matches, err := ParseMatches(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseMatches() error = %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
	if matches[0].Home != "Team A" || matches[0].Away != "Team B" {
		t.Fatalf("unexpected first match: %+v", matches[0])
	}
	if matches[0].HomeGoals != 2 || matches[0].AwayGoals != 1 {
		t.Fatalf("unexpected goals: %+v", matches[0])
	}
}

func TestSelectFirstNMatchesPerTeam(t *testing.T) {
	matches := []Match{
		{Home: "A", Away: "B"},
		{Home: "A", Away: "C"},
		{Home: "B", Away: "C"},
	}

	selected := SelectFirstNMatchesPerTeam(matches, 1)
	if len(selected) != 1 {
		t.Fatalf("expected 1 selected match, got %d", len(selected))
	}
	if selected[0].Home != "A" || selected[0].Away != "B" {
		t.Fatalf("unexpected selected match: %+v", selected[0])
	}
}

func TestBuildTableTiebreakers(t *testing.T) {
	matches := []Match{
		// X: 2 pts, GF 2, GA 1, goal average 2.0
		{Home: "X", Away: "Z", HomeGoals: 2, AwayGoals: 0},
		{Home: "W", Away: "X", HomeGoals: 1, AwayGoals: 0},
		// Y: 2 pts, GF 3, GA 2, goal average 1.5
		{Home: "Y", Away: "W", HomeGoals: 3, AwayGoals: 0},
		{Home: "Z", Away: "Y", HomeGoals: 2, AwayGoals: 0},
		// M and N tie on points and goal average; N ahead on goals scored.
		{Home: "M", Away: "Q", HomeGoals: 1, AwayGoals: 0},
		{Home: "Q", Away: "M", HomeGoals: 1, AwayGoals: 0},
		{Home: "N", Away: "R", HomeGoals: 2, AwayGoals: 1},
		{Home: "R", Away: "N", HomeGoals: 2, AwayGoals: 1},
	}

	table := BuildTable(matches)
	index := map[string]int{}
	for i, row := range table {
		index[row.Team] = i
	}
	if index["X"] > index["Y"] {
		t.Fatalf("expected X above Y by goal average, got X=%d Y=%d", index["X"], index["Y"])
	}
	if index["N"] > index["M"] {
		t.Fatalf("expected N above M by goals for, got N=%d M=%d", index["N"], index["M"])
	}
}

func TestWriteTableCSV(t *testing.T) {
	rows := []TableRow{{
		Position:     1,
		Team:         "A",
		Played:       1,
		Won:          1,
		Drawn:        0,
		Lost:         0,
		GoalsFor:     2,
		GoalsAgainst: 0,
		GoalAverage:  1e12,
		Points:       2,
	}}

	var out bytes.Buffer
	if err := WriteTableCSV(&out, rows); err != nil {
		t.Fatalf("WriteTableCSV() error = %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "position,team,played,won,drawn,lost,goals_for,goals_against,goal_average,points") {
		t.Fatalf("missing header in output: %q", got)
	}
	if !strings.Contains(got, "1,A,1,1,0,0,2,0,1000000000000.000,2") {
		t.Fatalf("missing row in output: %q", got)
	}
}
