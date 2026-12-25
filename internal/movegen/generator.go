// Package movegen provides high-performance chess move generation using bitboard operations.
package movegen

import "github.com/AdamGriffiths31/ChessEngine/internal/board"

// GenerateAllMoves generates all legal moves for the given player.
func GenerateAllMoves(b *board.Board, player Player) *MoveList {
	moveList := GeneratePseudoLegalMoves(b, player)
	filterLegalMovesInPlace(b, &sides[player], moveList)
	return moveList
}

// GeneratePseudoLegalMoves generates pseudo-legal moves without king safety validation.
// Callers must verify moves don't leave their own king in check before execution.
func GeneratePseudoLegalMoves(b *board.Board, player Player) *MoveList {
	moveList := GetMoveList()
	side := &sides[player]
	targets := ^b.GetColorBitboard(side.color)

	generatePawnMoves(b, side, moveList)
	generateKnightMoves(b, side, targets, moveList)
	generateBishopMoves(b, side, targets, moveList)
	generateRookMoves(b, side, targets, moveList)
	generateQueenMoves(b, side, targets, moveList)
	generateKingMoves(b, side, moveList)

	return moveList
}

// GenerateCaptures generates pseudo-legal captures and promotions only.
func GenerateCaptures(b *board.Board, player Player) *MoveList {
	moveList := GetMoveList()
	side := &sides[player]
	enemyPieces := b.GetColorBitboard(side.enemy)
	occupancy := b.AllPieces

	pawns := b.GetPieceBitboard(side.pawn)
	generatePawnCaptures(b, side, pawns, enemyPieces, moveList)
	generateEnPassantCaptures(b, side, pawns, moveList)

	promotionPushes := side.pushPawns(pawns) &^ occupancy & board.RankMask(side.promotionRank)
	for promotionPushes != 0 {
		toSquare, newBitboard := promotionPushes.PopLSB()
		promotionPushes = newBitboard

		addPromotionMoves(moveList, toSquare-side.push, toSquare, side, board.Empty)
	}

	generateKnightMoves(b, side, enemyPieces, moveList)
	generateBishopMoves(b, side, enemyPieces, moveList)
	generateRookMoves(b, side, enemyPieces, moveList)

	queens := b.GetPieceBitboard(side.queen)
	for queens != 0 {
		fromSquare, newBitboard := queens.PopLSB()
		queens = newBitboard

		captures := board.GetQueenAttacks(fromSquare, occupancy) & enemyPieces
		addStepMoves(b, moveList, fromSquare, captures, side.queen)
	}

	kings := b.GetPieceBitboard(side.king)
	if kings != 0 {
		fromSquare := kings.LSB()
		addStepMoves(b, moveList, fromSquare, board.GetKingAttacks(fromSquare)&enemyPieces, side.king)
	}

	return moveList
}

// CheckEvasionMask returns the squares a non-king move must reach to answer a
// check on the given player: the checker and the squares between it and the
// king, or none on a double check. It returns every square when not in check.
func CheckEvasionMask(b *board.Board, player Player) board.Bitboard {
	side := &sides[player]
	kingSquare := b.GetPieceBitboard(side.king).LSB()
	return checkEvasions(b.GetAttackersToSquare(kingSquare, side.enemy), kingSquare)
}

// IsKingInCheck checks if the king of the given player is currently in check.
// Returns false if king is not found.
func IsKingInCheck(b *board.Board, player Player) bool {
	return b.IsInCheck(sides[player].color)
}
