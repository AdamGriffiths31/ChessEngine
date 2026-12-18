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

func TestBitboardConsistency(t *testing.T) {
	t.Parallel()
	board := NewBoard()

	moves := []struct {
		rank, file int
		piece      Piece
	}{
		{0, 0, WhiteRook},
		{0, 4, WhiteKing},
		{1, 0, WhitePawn},
		{1, 1, WhitePawn},
		{3, 3, WhiteQueen},
		{7, 0, BlackRook},
		{7, 4, BlackKing},
		{6, 0, BlackPawn},
		{6, 1, BlackPawn},
		{4, 4, BlackQueen},
	}

	for _, move := range moves {
		board.SetPiece(move.rank, move.file, move.piece)
	}

	var calculatedWhite, calculatedBlack Bitboard

	for i := WhitePawnIndex; i <= WhiteKingIndex; i++ {
		calculatedWhite |= board.PieceBitboards[i]
	}

	for i := BlackPawnIndex; i <= BlackKingIndex; i++ {
		calculatedBlack |= board.PieceBitboards[i]
	}

	if board.WhitePieces != calculatedWhite {
		t.Error("White pieces bitboard doesn't match sum of white piece bitboards")
	}

	if board.BlackPieces != calculatedBlack {
		t.Error("Black pieces bitboard doesn't match sum of black piece bitboards")
	}

	if board.AllPieces != (calculatedWhite | calculatedBlack) {
		t.Error("All pieces bitboard doesn't match union of color bitboards")
	}

	for rank := range 8 {
		for file := range 8 {
			square := FileRankToSquare(file, rank)
			arrayPiece := board.GetPiece(rank, file)

			if arrayPiece == Empty {
				if board.AllPieces.HasBit(square) {
					t.Errorf("Square %s should be empty in bitboards but is occupied", SquareToString(square))
				}
			} else {
				if !board.GetPieceBitboard(arrayPiece).HasBit(square) {
					t.Errorf("Square %s should have %c in bitboard", SquareToString(square), arrayPiece)
				}

				if !board.AllPieces.HasBit(square) {
					t.Errorf("Square %s should be set in all pieces bitboard", SquareToString(square))
				}
			}
		}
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
