package utils

import (
	"masbench/internals/models"
	"strings"
	"testing"

	"github.com/go-gota/gota/dataframe"
)

func TestReadLegacySolveTimes(t *testing.T) {
	df := dataframe.ReadCSV(strings.NewReader(`LevelName,Time
long,"1,234.500"
multiple,"1,000,000"
short,3.125
malformed,"1,2"
`))
	if df.Err != nil {
		t.Fatal(df.Err)
	}
	rows := ToMap(df)
	for i, want := range []float64{1234.5, 1000000, 3.125, 0} {
		level := df.Elem(i, 0).String()
		if got := GetFloatFromDF(df, i, models.ColTime); got != want {
			t.Errorf("%s: time from dataframe = %v, want %v", level, got, want)
		}
		if got := GetFloatFromMap(rows[level], models.ColTime); got != want {
			t.Errorf("%s: time from map = %v, want %v", level, got, want)
		}
	}
}
