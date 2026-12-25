package eval

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestSEE(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		fen      string
		move     board.Move
		expected int
	}{
		{
			name: "Pawn takes pawn - equal exchange",
			fen:  "4k3/8/8/4p3/3P4/8/8/4K3 w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 3, File: 3},
				To:        board.Square{Rank: 4, File: 4},
				Piece:     board.WhitePawn,
				Captured:  board.BlackPawn,
				IsCapture: true,
			},
			expected: 100,
		},
		{
			name: "Queen takes pawn - undefended",
			fen:  "4k3/8/8/4p3/8/8/3Q4/4K3 w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 1, File: 3},
				To:        board.Square{Rank: 4, File: 4},
				Piece:     board.WhiteQueen,
				Captured:  board.BlackPawn,
				IsCapture: true,
			},
			expected: 100,
		},
		{
			name: "Queen takes defended pawn - losing capture",
			fen:  "4k3/8/8/4p3/3p4/8/3Q4/4K3 w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 1, File: 3},
				To:        board.Square{Rank: 3, File: 3},
				Piece:     board.WhiteQueen,
				Captured:  board.BlackPawn,
				IsCapture: true,
			},
			expected: -800,
		},
		{
			name: "Rook takes queen - great capture",
			fen:  "4k3/8/8/4q3/8/8/3R4/4K3 w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 1, File: 3},
				To:        board.Square{Rank: 4, File: 4},
				Piece:     board.WhiteRook,
				Captured:  board.BlackQueen,
				IsCapture: true,
			},
			expected: 900,
		},
		{
			name: "X-ray battery",
			fen:  "3r3k/8/8/3p4/8/8/3R4/3R3K w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 1, File: 3},
				To:        board.Square{Rank: 4, File: 3},
				Piece:     board.WhiteRook,
				Captured:  board.BlackPawn,
				IsCapture: true,
			},
			expected: 100,
		},
		{
			name: "En passant",
			fen:  "8/8/8/3pP3/8/8/8/8 w - d6 0 1",
			move: board.Move{
				From:        board.Square{Rank: 4, File: 4},
				To:          board.Square{Rank: 5, File: 3},
				Piece:       board.WhitePawn,
				Captured:    board.BlackPawn,
				IsEnPassant: true,
				IsCapture:   true,
			},
			expected: 100,
		},
		{
			name: "Queen promotion capture, recaptured by rook",
			fen:  "r3k3/1P6/8/r7/8/8/8/7K w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 6, File: 1},
				To:        board.Square{Rank: 7, File: 0},
				Piece:     board.WhitePawn,
				Captured:  board.BlackRook,
				Promotion: board.WhiteQueen,
				IsCapture: true,
			},
			expected: 400,
		},
		{
			name: "Queen promotion capture, square undefended",
			fen:  "n3k3/1P6/8/8/8/8/8/7K w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 6, File: 1},
				To:        board.Square{Rank: 7, File: 0},
				Piece:     board.WhitePawn,
				Captured:  board.BlackKnight,
				Promotion: board.WhiteQueen,
				IsCapture: true,
			},
			expected: 1120,
		},
		{
			name: "Underpromotion capture to knight, recaptured by king",
			fen:  "2bk4/1P6/8/8/8/8/8/7K w - - 0 1",
			move: board.Move{
				From:      board.Square{Rank: 6, File: 1},
				To:        board.Square{Rank: 7, File: 2},
				Piece:     board.WhitePawn,
				Captured:  board.BlackBishop,
				Promotion: board.WhiteKnight,
				IsCapture: true,
			},
			expected: 230,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := testutil.MustFromFEN(t, tt.fen)
			calc := &SEECalculator{}

			result := calc.SEE(b, tt.move)
			if result != tt.expected {
				t.Errorf("SEE() = %d, expected %d", result, tt.expected)
			}
		})
	}
}

func BenchmarkSEE_SimpleCapture(b *testing.B) {
	testBoard := testutil.MustFromFEN(b, "8/8/8/4p3/3P4/8/8/8 w - - 0 1")
	calc := &SEECalculator{}
	move := board.Move{
		From:      board.Square{Rank: 3, File: 3},
		To:        board.Square{Rank: 4, File: 4},
		Piece:     board.WhitePawn,
		Captured:  board.BlackPawn,
		IsCapture: true,
	}

	b.ResetTimer()
	for range b.N {
		calc.SEE(testBoard, move)
	}
}
