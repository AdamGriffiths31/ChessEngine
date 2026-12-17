package bench

import (
	"fmt"
	"strings"
	"testing"
)

func TestLineRingMatchesUnboundedTail(t *testing.T) {
	t.Parallel()

	for _, n := range []int{0, 1, 2, 19, 20, 21, 45} {
		var b strings.Builder
		var ring lineRing
		for i := range n {
			line := fmt.Sprintf("line %d", i)
			// A blank final line changes the old TrimRight count, so keep the
			// last line non-empty. Internal blanks still have to round-trip.
			if i%5 == 0 && i != n-1 {
				line = ""
			}
			b.WriteString(line)
			b.WriteByte('\n')
			ring.add(line)
		}
		if got, want := ring.String(), unboundedTail(b.String(), sprtErrorTailLines); got != want {
			t.Errorf("n=%d\ngot  %q\nwant %q", n, got, want)
		}
	}
}

func TestLineRingKeepsShortLogWithBlankLines(t *testing.T) {
	t.Parallel()

	var ring lineRing
	for _, line := range []string{"a", "", "b", ""} {
		ring.add(line)
	}
	const raw = "a\n\nb\n\n"
	if got, want := ring.String(), unboundedTail(raw, sprtErrorTailLines); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// unboundedTail is the previous rawLog tail: the whole log when it is short
// enough (including its trailing newline), otherwise the last n lines with
// no trailing newline.
func unboundedTail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}
