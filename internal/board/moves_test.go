package board

import (
	"testing"
)

func TestMakeMoveFromEmptySquareFails(t *testing.T) {
	t.Parallel()
	board, err := FromFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	move := Move{From: Square{File: 4, Rank: 3}, To: Square{File: 4, Rank: 4}, Piece: Empty, Promotion: Empty}
	if err := board.MakeMove(move); err == nil {
		t.Error("MakeMove from an empty square succeeded, want an error")
	}
}

func TestUnmakeMoveWithMissingPiece(t *testing.T) {
	t.Parallel()
	board, err := FromFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatalf("Failed to create board from FEN: %v", err)
	}

	move := Move{
		From: Square{4, 1},
		To:   Square{4, 3},
	}

	undo, err := board.MakeMoveWithUndo(move)
	if err != nil {
		t.Fatalf("MakeMoveWithUndo failed: %v", err)
	}

	if undo.Move.Piece != WhitePawn {
		t.Errorf("MakeMoveWithUndo didn't set piece correctly: got %c", undo.Move.Piece)
	}

	board.UnmakeMove(undo)

	if board.GetPiece(1, 4) != WhitePawn {
		t.Error("Pawn not restored after unmake")
	}
}

func BenchmarkUnmakeMove(b *testing.B) {
	board, err := FromFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		b.Fatalf("Failed to create board from FEN: %v", err)
	}
	move := Move{From: Square{4, 1}, To: Square{4, 3}, Piece: WhitePawn}

	b.ResetTimer()
	for range b.N {
		undo, err := board.MakeMoveWithUndo(move)
		if err != nil {
			b.Fatalf("Failed to make move: %v", err)
		}
		board.UnmakeMove(undo)
	}
}

func TestNullMove(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fen  string
		want string
	}{
		{"white to move",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 1 1"},
		{"black to move bumps the full-move number",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 5 10",
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 6 11"},
		{"en passant target is cleared",
			"rnbqkbnr/ppp1pppp/8/3pP3/8/8/PPPP1PPP/RNBQKBNR w KQkq d6 0 3",
			"rnbqkbnr/ppp1pppp/8/3pP3/8/8/PPPP1PPP/RNBQKBNR b KQkq - 1 3"},
		{"castling rights are kept",
			"r3k2r/pppppppp/8/8/8/8/PPPPPPPP/R3K2R w KQkq - 15 20",
			"r3k2r/pppppppp/8/8/8/8/PPPPPPPP/R3K2R b KQkq - 16 20"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, err := FromFEN(tt.fen)
			if err != nil {
				t.Fatalf("FromFEN: %v", err)
			}

			undo := board.MakeNullMove()
			if got := board.ToFEN(); got != tt.want {
				t.Errorf("after null move:\n got %s\nwant %s", got, tt.want)
			}

			board.UnmakeNullMove(undo)
			if got := board.ToFEN(); got != tt.fen {
				t.Errorf("after unmake:\n got %s\nwant %s", got, tt.fen)
			}
		})
	}
}
