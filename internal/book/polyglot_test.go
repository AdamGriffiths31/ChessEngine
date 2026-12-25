package book

import (
	"fmt"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func polyglotEncode(fromFile, fromRank, toFile, toRank int) uint16 {
	from := fromRank*8 + fromFile
	to := toRank*8 + toFile
	return uint16(from<<FromSquareShift) | uint16(to)
}

func queenPromotion(encoded uint16) uint16 {
	return encoded | uint16(PromotionQueen<<PromotionShift)
}

func TestDecodeMove(t *testing.T) {
	const startPos = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR %s KQkq - 0 1"
	tests := []struct {
		name        string
		fen         string
		encoded     uint16
		wantTo      board.Square
		wantPromoTo board.Piece
	}{
		{"white kingside castling", fmt.Sprintf(startPos, "w"), polyglotEncode(4, 0, 7, 0), board.Square{File: 6, Rank: 0}, 0},
		{"white queenside castling", fmt.Sprintf(startPos, "w"), polyglotEncode(4, 0, 0, 0), board.Square{File: 2, Rank: 0}, 0},
		{"black kingside castling", fmt.Sprintf(startPos, "b"), polyglotEncode(4, 7, 7, 7), board.Square{File: 6, Rank: 7}, 0},
		{"ordinary king step is not castling", fmt.Sprintf(startPos, "w"), polyglotEncode(4, 0, 4, 1), board.Square{File: 4, Rank: 1}, 0},
		{"white promotion gets a white piece", "7k/1P6/8/8/8/8/8/8 w - - 0 1", queenPromotion(polyglotEncode(1, 6, 1, 7)), board.Square{File: 1, Rank: 7}, board.WhiteQueen},
		{"black promotion gets a black piece", "8/8/8/8/8/8/1p6/7K b - - 0 1", queenPromotion(polyglotEncode(1, 1, 1, 0)), board.Square{File: 1, Rank: 0}, board.BlackQueen},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := testutil.MustFromFEN(t, tt.fen)
			move, err := new(PolyglotBook).decodeMove(tt.encoded, b)
			if err != nil {
				t.Fatalf("decodeMove: %v", err)
			}

			if move.To != tt.wantTo {
				t.Errorf("To = %v, want %v", move.To, tt.wantTo)
			}
			if tt.wantPromoTo != 0 && move.Promotion != tt.wantPromoTo {
				t.Errorf("Promotion = %c, want %c", move.Promotion, tt.wantPromoTo)
			}
		})
	}
}

func TestDecodeMoveErrors(t *testing.T) {
	start := testutil.MustFromFEN(t, board.StartFEN)
	tests := []struct {
		name    string
		encoded uint16
	}{
		{"no piece on the from square", polyglotEncode(4, 3, 4, 4)},
		{"invalid promotion code", polyglotEncode(4, 1, 4, 3) | uint16(7<<PromotionShift)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := new(PolyglotBook).decodeMove(tt.encoded, start); err == nil {
				t.Error("decodeMove succeeded, want an error")
			}
		})
	}
}
