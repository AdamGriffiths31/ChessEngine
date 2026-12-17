package eval

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func TestEvaluateOpenFilesNearKing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		fen        string
		kingSquare int
		expected   int
	}{
		{
			name:       "no_open_files",
			fen:        "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			kingSquare: 4,
			expected:   0,
		},
		{
			name:       "one_open_file",
			fen:        "rnbqkbnr/pp1ppppp/8/8/8/8/PP1PPPPP/RNBQKBNR w KQkq - 0 1",
			kingSquare: 4,
			expected:   0,
		},
		{
			name:       "multiple_open_files",
			fen:        "rnbqkbnr/p2p2pp/8/8/8/8/P2P2PP/RNBQKBNR w KQkq - 0 1",
			kingSquare: 4,
			expected:   -40,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := board.FromFEN(tt.fen)
			if err != nil {
				t.Fatalf("Failed to create board from FEN: %v", err)
			}

			score := evaluateOpenFilesNearKing(b, tt.kingSquare)
			if score != tt.expected {
				t.Errorf("%s: expected %d, got %d", tt.name, tt.expected, score)
			}
		})
	}
}
