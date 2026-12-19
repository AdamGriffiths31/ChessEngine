package eval

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

const (
	// OpenFileNearKing is the penalty per open file next to the king.
	OpenFileNearKing = -20

	kingThreatWeight = 25
)

func evaluateKings(b *board.Board) int {
	return evaluateKingSafety(b, b.GetPieceBitboard(board.WhiteKing), true) -
		evaluateKingSafety(b, b.GetPieceBitboard(board.BlackKing), false)
}

func evaluateKingSafety(b *board.Board, king board.Bitboard, isWhite bool) int {
	if king == 0 {
		return 0
	}
	kingSquare := king.LSB()
	return evaluateOpenFilesNearKing(b, kingSquare) + evaluateBasicThreats(b, kingSquare, isWhite)
}

func evaluateOpenFilesNearKing(b *board.Board, kingSquare int) int {
	score := 0
	file := kingSquare % 8

	allPawns := b.GetPieceBitboard(board.WhitePawn) | b.GetPieceBitboard(board.BlackPawn)

	for f := max(0, file-1); f <= min(7, file+1); f++ {
		if isFileOpen(allPawns, f) {
			score += OpenFileNearKing
		}
	}

	return score
}

func evaluateBasicThreats(b *board.Board, kingSquare int, isWhite bool) int {
	var enemyPieces board.Bitboard
	if isWhite {
		enemyPieces = b.BlackPieces &^ (b.GetPieceBitboard(board.BlackPawn) | b.GetPieceBitboard(board.BlackKing))
	} else {
		enemyPieces = b.WhitePieces &^ (b.GetPieceBitboard(board.WhitePawn) | b.GetPieceBitboard(board.WhiteKing))
	}

	threatsNearKing := (enemyPieces & board.KingAttacks[kingSquare].SetBit(kingSquare)).PopCount()

	if threatsNearKing >= 2 {
		return -threatsNearKing * threatsNearKing * kingThreatWeight
	}

	return 0
}
