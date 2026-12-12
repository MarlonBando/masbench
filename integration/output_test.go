//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"
)

func TestHideClientOutput(t *testing.T) {
	const (
		start  = "Running benchmark: r\n"
		solved = "[server][info] Level solved: Yes.\n"
		end    = "\033[32mBenchmark run completed successfully.\033[0m\n"
		trace  = "secret/file.go:1 +0x1\n"
	)
	for name, c := range map[string]struct {
		out, want string
		hidden    int
	}{
		"known lines":          {start + solved + end + "after\n", start + solved + end + "after\n", 0},
		"client lines":         {start + solved + trace + solved + end, start + solved + solved + end, 1},
		"damaged first line":   {start + "[server][info] " + trace + trace + solved, start + solved, 2},
		"text before a line":   {start + "secret" + solved + trace + end, start + end, 2},
		"text after a line":    {start + strings.TrimSuffix(solved, "\n") + trace + end, start + end, 1},
		"text before the end":  {start + solved + "secret" + end + trace, start + solved, 2},
		"server never started": {start + "no jar\n", start + "no jar\n", 0},
	} {
		want := c.want
		if c.hidden > 0 {
			want += fmt.Sprintf("[%d lines hidden, they may come from the client]\n", c.hidden)
		}
		if got := hideClientOutput(c.out); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}
