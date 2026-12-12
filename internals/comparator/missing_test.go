package comparator

import (
	"math"
	"testing"
)

// A level that timed out or crashed has no Generated, Explored or memory
// values, which the dataframe fills with NaN. Comparing such a run with
// another must not call the empty cells a change.

func TestMissingInBothRunsIsUnchanged(t *testing.T) {
	got := compareMetric(math.NaN(), math.NaN(), true)

	if got.Status != "unchanged" {
		t.Errorf("status = %q, want unchanged", got.Status)
	}
	if got.IsImprovement {
		t.Error("missing values must not read as an improvement")
	}
	if math.IsNaN(got.Diff) || got.Diff != 0 {
		t.Errorf("diff = %v, want 0", got.Diff)
	}
}

func TestMissingInOneRunIsNotARegression(t *testing.T) {
	for _, vals := range [][2]float64{{math.NaN(), 12}, {12, math.NaN()}} {
		got := compareMetric(vals[0], vals[1], true)

		if got.Status != "unknown" {
			t.Errorf("compareMetric(%v, %v).Status = %q, want unknown", vals[0], vals[1], got.Status)
		}
		if got.IsImprovement {
			t.Errorf("compareMetric(%v, %v) reads as an improvement", vals[0], vals[1])
		}
		if !math.IsNaN(got.DiffPct) {
			t.Errorf("compareMetric(%v, %v).DiffPct = %v, want NaN so no percentage is shown", vals[0], vals[1], got.DiffPct)
		}
	}
}
func TestMissingValuesAreShownWithoutNaN(t *testing.T) {
	missing := compareMetric(math.NaN(), math.NaN(), true)

	if got := metricValues(0, missing); got != "- vs -" {
		t.Errorf("metricValues = %q, want - vs -", got)
	}
	if got := metricDelta(missing); got != "-" {
		t.Errorf("metricDelta = %q, want -", got)
	}

	one := compareMetric(math.NaN(), 12, true)
	if got := metricValues(0, one); got != "- vs 12" {
		t.Errorf("metricValues = %q, want - vs 12", got)
	}
	if got := metricDelta(one); got != "-" {
		t.Errorf("metricDelta = %q, want -", got)
	}
}
