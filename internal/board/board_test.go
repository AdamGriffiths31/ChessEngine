package board

import (
	"testing"
)

func TestFromFEN_EnPassantField(t *testing.T) {
	t.Parallel()
	const boardPart = "8/8/8/8/8/8/8/8"
	testCases := []struct {
		name             string
		fen              string
		wantErr          bool
		wantHasEnPassant bool
		wantFile         int
		wantRank         int
	}{
		{name: "dash_no_en_passant", fen: boardPart + " w - - 0 1", wantErr: false, wantHasEnPassant: false},
		{name: "valid_e3", fen: boardPart + " w - e3 0 1", wantErr: false, wantHasEnPassant: true, wantFile: 4, wantRank: 2},
		{name: "valid_e6", fen: boardPart + " w - e6 0 1", wantErr: false, wantHasEnPassant: true, wantFile: 4, wantRank: 5},
		{name: "one_char_crasher", fen: boardPart + " w - e 0 1", wantErr: true},
		{name: "empty_field", fen: boardPart + " w -  0 1", wantErr: true},
		{name: "three_char", fen: boardPart + " w - e34 0 1", wantErr: true},
		{name: "out_of_range_square", fen: boardPart + " w - z9 0 1", wantErr: true},
		{name: "valid_shape_wrong_rank", fen: boardPart + " w - e4 0 1", wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b, err := FromFEN(tc.fen)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("FromFEN(%q): expected error, got valid board", tc.fen)
				}
				if b != nil {
					t.Errorf("FromFEN(%q): expected nil board on error, got %+v", tc.fen, b)
				}
				return
			}
			if err != nil {
				t.Fatalf("FromFEN(%q): unexpected error: %v", tc.fen, err)
			}
			square, hasEnPassant := b.GetEnPassantTarget()
			if hasEnPassant != tc.wantHasEnPassant {
				t.Fatalf("FromFEN(%q): hasEnPassant = %v, want %v", tc.fen, hasEnPassant, tc.wantHasEnPassant)
			}
			if hasEnPassant {
				if square != NewSquare(tc.wantFile, tc.wantRank) {
					t.Errorf("FromFEN(%q): en passant square = %+v, want {File:%d Rank:%d}", tc.fen, square, tc.wantFile, tc.wantRank)
				}
			}
		})
	}
}

func BenchmarkSetPieceWithBitboards(b *testing.B) {
	board := NewBoard()
	b.ResetTimer()
	for i := range b.N {
		rank := i % 8
		file := (i / 8) % 8
		piece := WhitePawn
		if i%2 == 0 {
			piece = BlackPawn
		}
		board.SetPiece(rank, file, piece)
	}
}
