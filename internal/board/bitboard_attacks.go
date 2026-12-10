package board

// IsSquareAttackedByColor checks if a square is attacked by pieces of a given color
func (b *Board) IsSquareAttackedByColor(square int, color BitboardColor) bool {
	if square < 0 || square > 63 {
		return false
	}

	if b.isSquareAttackedByPawns(square, color) {
		return true
	}

	if b.isSquareAttackedByKnights(square, color) {
		return true
	}

	if b.isSquareAttackedBySlidingPieces(square, color) {
		return true
	}

	if b.isSquareAttackedByKing(square, color) {
		return true
	}

	return false
}

func (b *Board) isSquareAttackedByPawns(square int, color BitboardColor) bool {
	oppositeColor := OppositeBitboardColor(color)
	pawnAttacks := GetPawnAttacks(square, oppositeColor)

	var pawnBitboard Bitboard
	if color == BitboardWhite {
		pawnBitboard = b.GetPieceBitboard(WhitePawn)
	} else {
		pawnBitboard = b.GetPieceBitboard(BlackPawn)
	}

	return (pawnAttacks & pawnBitboard) != 0
}

func (b *Board) isSquareAttackedByKnights(square int, color BitboardColor) bool {
	knightAttacks := GetKnightAttacks(square)

	var knightBitboard Bitboard
	if color == BitboardWhite {
		knightBitboard = b.GetPieceBitboard(WhiteKnight)
	} else {
		knightBitboard = b.GetPieceBitboard(BlackKnight)
	}

	return (knightAttacks & knightBitboard) != 0
}

func (b *Board) isSquareAttackedBySlidingPieces(square int, color BitboardColor) bool {
	occupancy := b.AllPieces

	bishopAttacks := GetBishopAttacks(square, occupancy)
	rookAttacks := GetRookAttacks(square, occupancy)

	if color == BitboardWhite {
		if (bishopAttacks & (b.GetPieceBitboard(WhiteBishop) | b.GetPieceBitboard(WhiteQueen))) != 0 {
			return true
		}
		if (rookAttacks & (b.GetPieceBitboard(WhiteRook) | b.GetPieceBitboard(WhiteQueen))) != 0 {
			return true
		}
	} else {
		if (bishopAttacks & (b.GetPieceBitboard(BlackBishop) | b.GetPieceBitboard(BlackQueen))) != 0 {
			return true
		}
		if (rookAttacks & (b.GetPieceBitboard(BlackRook) | b.GetPieceBitboard(BlackQueen))) != 0 {
			return true
		}
	}

	return false
}

func (b *Board) isSquareAttackedByKing(square int, color BitboardColor) bool {
	kingAttacks := GetKingAttacks(square)

	var kingBitboard Bitboard
	if color == BitboardWhite {
		kingBitboard = b.GetPieceBitboard(WhiteKing)
	} else {
		kingBitboard = b.GetPieceBitboard(BlackKing)
	}

	return (kingAttacks & kingBitboard) != 0
}

// GetAttackersToSquare returns a bitboard of all pieces of the given color that attack the square
func (b *Board) GetAttackersToSquare(square int, color BitboardColor) Bitboard {
	return b.GetAttackersToSquareWithOccupancy(square, color, b.AllPieces)
}

// GetAttackersToSquareWithOccupancy returns a bitboard of all pieces of the given color that
// attack the square, computing sliding attacks against the supplied occupancy instead of the
// board's current occupancy.
func (b *Board) GetAttackersToSquareWithOccupancy(square int, color BitboardColor, occupancy Bitboard) Bitboard {
	var attackers Bitboard

	if square < 0 || square > 63 {
		return attackers
	}

	oppositeColor := OppositeBitboardColor(color)
	pawnAttacks := GetPawnAttacks(square, oppositeColor)
	var pawnBitboard Bitboard
	if color == BitboardWhite {
		pawnBitboard = b.GetPieceBitboard(WhitePawn)
	} else {
		pawnBitboard = b.GetPieceBitboard(BlackPawn)
	}
	attackers |= pawnAttacks & pawnBitboard

	knightAttacks := GetKnightAttacks(square)
	var knightBitboard Bitboard
	if color == BitboardWhite {
		knightBitboard = b.GetPieceBitboard(WhiteKnight)
	} else {
		knightBitboard = b.GetPieceBitboard(BlackKnight)
	}
	attackers |= knightAttacks & knightBitboard

	rookAttacks := GetRookAttacks(square, occupancy)
	bishopAttacks := GetBishopAttacks(square, occupancy)

	if color == BitboardWhite {
		attackers |= rookAttacks & (b.GetPieceBitboard(WhiteRook) | b.GetPieceBitboard(WhiteQueen))
		attackers |= bishopAttacks & (b.GetPieceBitboard(WhiteBishop) | b.GetPieceBitboard(WhiteQueen))
	} else {
		attackers |= rookAttacks & (b.GetPieceBitboard(BlackRook) | b.GetPieceBitboard(BlackQueen))
		attackers |= bishopAttacks & (b.GetPieceBitboard(BlackBishop) | b.GetPieceBitboard(BlackQueen))
	}

	kingAttacks := GetKingAttacks(square)
	var kingBitboard Bitboard
	if color == BitboardWhite {
		kingBitboard = b.GetPieceBitboard(WhiteKing)
	} else {
		kingBitboard = b.GetPieceBitboard(BlackKing)
	}
	attackers |= kingAttacks & kingBitboard

	return attackers
}

// IsInCheck checks if the king of the given color is in check
func (b *Board) IsInCheck(color BitboardColor) bool {
	var kingBitboard Bitboard
	if color == BitboardWhite {
		kingBitboard = b.GetPieceBitboard(WhiteKing)
	} else {
		kingBitboard = b.GetPieceBitboard(BlackKing)
	}

	if kingBitboard == 0 {
		return false
	}

	kingSquare := kingBitboard.LSB()
	if kingSquare == -1 {
		return false
	}

	oppositeColor := OppositeBitboardColor(color)
	return b.IsSquareAttackedByColor(kingSquare, oppositeColor)
}

// GetPieceOnSquare returns the piece on a square
func (b *Board) GetPieceOnSquare(square int) Piece {
	if square < 0 || square > 63 {
		return Empty
	}

	return b.Mailbox[square]
}
