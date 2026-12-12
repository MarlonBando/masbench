//go:build integration

package integration

import (
	"testing"

	"masbench/internals/models"
)

func TestRunSolvesLevel(t *testing.T) {
	p := newProject(t)
	p.addLevels("SAsimple1")

	res := p.masbench("run", "first", "-a", "greedy")
	if res.ExitCode != 0 {
		t.Fatalf("exit code %d\n%s", res.ExitCode, res.Output)
	}
	rows := p.results("first")
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1: %v\n%s", len(rows), rows, res.Output)
	}
	row := rows["SAsimple1"]
	if row[models.ColSolved] != models.SolvedYes || row[models.ColActions] != "25" {
		t.Fatalf("got %v, want SAsimple1 solved in 25 actions\n%s", row, res.Output)
	}
}
