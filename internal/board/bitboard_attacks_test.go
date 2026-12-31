package board

import "testing"

func TestIsSquareAttackedByColor(t *testing.T) {
	t.Parallel()
	board := NewBoard()
	board.SetPiece(1, 1, WhitePawn)
	board.SetPiece(2, 2, WhiteKnight)
	board.SetPiece(0, 0, WhiteRook)
	board.SetPiece(3, 3, WhiteBishop)
	board.SetPiece(4, 4, WhiteQueen)
	board.SetPiece(0, 4, WhiteKing)

	tests := []struct {
		square int
		reason string
	}{
		{C3, "pawn on b2"},
		{A3, "pawn on b2"},
		{B1, "knight on c3"},
		{D5, "knight on c3"},
		{A2, "rook on a1"},
		{C1, "rook on a1"},
		{A8, "rook on a1"},
		{F2, "bishop on d4"},
		{C5, "bishop on d4"},
		{E6, "queen on e5"},
		{A5, "queen on e5"},
		{H8, "queen on e5"},
		{D1, "king on e1"},
		{F1, "king on e1"},
	}
	for _, tt := range tests {
		if !board.IsSquareAttackedByColor(tt.square, BitboardWhite) {
			t.Errorf("%s should be attacked by White (%s)", SquareToString(tt.square), tt.reason)
		}
	}
}

func TestSlidingPieceAttacksWithBlockers(t *testing.T) {
	t.Parallel()
	board := NewBoard()
	board.SetPiece(0, 0, WhiteRook)
	board.SetPiece(0, 3, BlackPawn)

	for _, square := range []int{B1, C1, D1} {
		if !board.IsSquareAttackedByColor(square, BitboardWhite) {
			t.Errorf("rook on a1 should attack %s", SquareToString(square))
		}
	}
	for _, square := range []int{E1, F1, G1, H1} {
		if board.IsSquareAttackedByColor(square, BitboardWhite) {
			t.Errorf("rook on a1 should not attack %s (beyond the blocker)", SquareToString(square))
		}
	}
}

func TestGetAttackersToSquare(t *testing.T) {
	t.Parallel()
	board := NewBoard()
	board.SetPiece(2, 3, WhitePawn)
	board.SetPiece(2, 2, WhiteKnight)
	board.SetPiece(3, 0, WhiteRook)
	board.SetPiece(1, 1, WhiteBishop)

	got := board.GetAttackersToSquare(E4, BitboardWhite)
	want := bitboardOf(D3, C3, A4)
	if got != want {
		t.Errorf("attackers of e4 = %v, want %v", got.BitList(), want.BitList())
	}
}

func TestIsInCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		setup     func(*Board)
		whiteInCk bool
		blackInCk bool
	}{
		{"empty board", func(*Board) {}, false, false},
		{"white king on a rook's file", func(b *Board) {
			b.SetPiece(0, 4, WhiteKing)
			b.SetPiece(7, 4, BlackRook)
		}, true, false},
		{"black king on a bishop's diagonal", func(b *Board) {
			b.SetPiece(7, 4, BlackKing)
			b.SetPiece(6, 3, WhiteBishop)
		}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board := NewBoard()
			tt.setup(board)
			if got := board.IsInCheck(BitboardWhite); got != tt.whiteInCk {
				t.Errorf("IsInCheck(White) = %v, want %v", got, tt.whiteInCk)
			}
			if got := board.IsInCheck(BitboardBlack); got != tt.blackInCk {
				t.Errorf("IsInCheck(Black) = %v, want %v", got, tt.blackInCk)
			}
		})
	}
}

func benchBoard(b *testing.B) *Board {
	b.Helper()
	board, err := FromFEN("r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4")
	if err != nil {
		b.Fatal(err)
	}
	return board
}

func BenchmarkIsSquareAttackedByColor(b *testing.B) {
	board := benchBoard(b)
	b.ResetTimer()
	for range b.N {
		_ = board.IsSquareAttackedByColor(E4, BitboardWhite)
	}
}

func BenchmarkIsInCheck(b *testing.B) {
	board := benchBoard(b)
	b.ResetTimer()
	for range b.N {
		_ = board.IsInCheck(BitboardWhite)
	}
}
