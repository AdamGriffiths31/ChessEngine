package movegen

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func generateBishopMoves(b *board.Board, side *sideInfo, targets board.Bitboard, moveList *MoveList) {
	bishops := b.GetPieceBitboard(side.bishop)

	for bishops != 0 {
		fromSquare, newBitboard := bishops.PopLSB()
		bishops = newBitboard

		attacks := board.GetBishopAttacks(fromSquare, b.AllPieces)
		addStepMoves(b, moveList, fromSquare, attacks&targets, side.bishop)
	}
}

func generateRookMoves(b *board.Board, side *sideInfo, targets board.Bitboard, moveList *MoveList) {
	rooks := b.GetPieceBitboard(side.rook)

	for rooks != 0 {
		fromSquare, newBitboard := rooks.PopLSB()
		rooks = newBitboard

		attacks := board.GetRookAttacks(fromSquare, b.AllPieces)
		addStepMoves(b, moveList, fromSquare, attacks&targets, side.rook)
	}
}

func generateQueenMoves(b *board.Board, side *sideInfo, targets board.Bitboard, moveList *MoveList) {
	queens := b.GetPieceBitboard(side.queen)

	for queens != 0 {
		fromSquare, newBitboard := queens.PopLSB()
		queens = newBitboard

		rookAttacks := board.GetRookAttacks(fromSquare, b.AllPieces)
		addStepMoves(b, moveList, fromSquare, rookAttacks&targets, side.queen)

		bishopAttacks := board.GetBishopAttacks(fromSquare, b.AllPieces)
		addStepMoves(b, moveList, fromSquare, bishopAttacks&targets, side.queen)
	}
}
