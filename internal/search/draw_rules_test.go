package search

import (
	"context"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func searchScore(t *testing.T, fen string, depth int) int {
	t.Helper()
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(16)
	b := testutil.MustFromFEN(t, fen)
	r := engine.FindBestMove(context.Background(), b, movegen.SideToMove(b), Config{MaxDepth: depth})
	return int(r.Score)
}

func TestDrawRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		fen   string
		depth int
		ok    func(int) bool
	}{
		{"KvK", "8/8/4k3/8/8/4K3/8/8 w - - 0 1", 6, func(s int) bool { return s == 0 }},
		{"KBvK", "8/8/4k3/8/8/4K3/4B3/8 w - - 0 1", 6, func(s int) bool { return s == 0 }},
		{"KNvK", "8/8/4k3/8/8/4K3/4N3/8 w - - 0 1", 6, func(s int) bool { return s == 0 }},
		{"KvKB", "8/8/4k3/8/8/4K3/4b3/8 w - - 0 1", 6, func(s int) bool { return s == 0 }},
		{"KvKN", "8/8/4k3/8/8/4K3/4n3/8 b - - 0 1", 6, func(s int) bool { return s == 0 }},
		{"KRvK", "8/8/4k3/8/8/4K3/8/R7 w - - 0 1", 6, func(s int) bool { return s != 0 }},
		{"KPvK", "8/8/4k3/8/8/4K3/4P3/8 w - - 0 1", 6, func(s int) bool { return s != 0 }},
		{"KBBvK", "8/8/4k3/8/8/4K3/3BB3/8 w - - 0 1", 6, func(s int) bool { return s != 0 }},
		{"KRvKB", "8/8/4k3/8/8/4K3/4R3/5b2 w - - 0 1", 6, func(s int) bool { return s != 0 }},
		{"KNNvK", "8/8/4k3/8/8/4K3/3NN3/8 w - - 0 1", 6, func(s int) bool { return s != 0 }},
		{"KRvK at halfmove 99", "8/8/4k3/8/8/4K3/8/R7 w - - 99 100", 6, func(s int) bool { return s == 0 }},
		{"KRvK at halfmove 0", "8/8/4k3/8/8/4K3/8/R7 w - - 0 1", 6, func(s int) bool { return s > 0 }},
		{"mate on the 100th halfmove", "6k1/5ppp/8/8/8/8/5PPP/R5K1 w - - 99 100", 4, func(s int) bool { return s >= 29000 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := searchScore(t, tt.fen, tt.depth); !tt.ok(got) {
				t.Errorf("score = %d", got)
			}
		})
	}
}
