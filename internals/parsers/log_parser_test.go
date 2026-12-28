package parsers

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
)

func TestParseLogToCSVTime(t *testing.T) {
	dir := t.TempDir()
	logFile := filepath.Join(dir, "run.log")
	results := filepath.Join(dir, "results.csv")
	const log = "[server][info] Running client on level file: long.lvl\n" +
		"[server][info] Time to solve: 1,234.500 s\n" +
		"[server][info] Running client on level file: plain.lvl\n" +
		"[server][info] Time to solve: 1234.500 s\n" +
		"[server][info] Running client on level file: short.lvl\n" +
		"[server][info] Time to solve: 3.000 s\n" +
		"[server][info] Running client on level file: malformed.lvl\n" +
		"[server][info] Time to solve: 1,2 s\n"
	if err := os.WriteFile(logFile, []byte(log), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ParseLogToCSV(logFile, results); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(results)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("got %d rows, want header and 4 levels", len(rows))
	}
	for i, want := range []string{"1234.500", "1234.500", "3.000", ""} {
		if got := rows[i+1][3]; got != want {
			t.Errorf("level %s: Time = %q, want %q", rows[i+1][0], got, want)
		}
	}
}
