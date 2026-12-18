package search

import (
	"context"
	"testing"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

func findBestMove(t *testing.T, fen string, player movegen.Player, depth int) board.Move {
	t.Helper()
	b, err := board.FromFEN(fen)
	if err != nil {
		t.Fatalf("bad FEN %q: %v", fen, err)
	}
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(8)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result := engine.FindBestMove(ctx, b, player, Config{MaxDepth: depth})
	return result.BestMove
}

func TestFindBestMove_TacticalCorrectnessAcrossIterations(t *testing.T) {
	tests := []struct {
		name   string
		fen    string
		player movegen.Player
		from   board.Square
		to     board.Square
	}{
		{
			name:   "white rook wins hanging queen",
			fen:    "4k3/8/8/4q3/8/8/4R3/4K3 w - - 0 1",
			player: movegen.White,
			from:   board.Square{File: 4, Rank: 1},
			to:     board.Square{File: 4, Rank: 4},
		},
		{
			name:   "black rook wins hanging queen",
			fen:    "4k3/3r4/8/8/3Q4/8/8/4K3 b - - 0 1",
			player: movegen.Black,
			from:   board.Square{File: 3, Rank: 6},
			to:     board.Square{File: 3, Rank: 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findBestMove(t, tt.fen, tt.player, 5)
			if got.From != tt.from || got.To != tt.to {
				t.Errorf("expected %v->%v, got %v->%v", tt.from, tt.to, got.From, got.To)
			}
		})
	}
}
