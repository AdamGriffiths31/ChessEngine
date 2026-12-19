package board

// colorBitboards returns the six piece bitboards of color, indexed by the
// White*Index constants.
func (b *Board) colorBitboards(color BitboardColor) *[6]Bitboard {
	return (*[6]Bitboard)(b.PieceBitboards[6*int(color&1):])
}

// IsSquareAttackedByColor checks if a square is attacked by pieces of a given color
func (b *Board) IsSquareAttackedByColor(square int, color BitboardColor) bool {
	if square < 0 || square > 63 {
		return false
	}

	p := b.colorBitboards(color)
	return GetPawnAttacks(square, OppositeBitboardColor(color))&p[WhitePawnIndex] != 0 ||
		GetKnightAttacks(square)&p[WhiteKnightIndex] != 0 ||
		GetBishopAttacks(square, b.AllPieces)&(p[WhiteBishopIndex]|p[WhiteQueenIndex]) != 0 ||
		GetRookAttacks(square, b.AllPieces)&(p[WhiteRookIndex]|p[WhiteQueenIndex]) != 0 ||
		GetKingAttacks(square)&p[WhiteKingIndex] != 0
}

// GetAttackersToSquare returns a bitboard of all pieces of the given color that attack the square
func (b *Board) GetAttackersToSquare(square int, color BitboardColor) Bitboard {
	return b.GetAttackersToSquareWithOccupancy(square, color, b.AllPieces)
}

// GetAttackersToSquareWithOccupancy returns a bitboard of all pieces of the given color that
// attack the square, computing sliding attacks against the supplied occupancy instead of the
// board's current occupancy.
func (b *Board) GetAttackersToSquareWithOccupancy(square int, color BitboardColor, occupancy Bitboard) Bitboard {
	if square < 0 || square > 63 {
		return 0
	}

	p := b.colorBitboards(color)
	return GetPawnAttacks(square, OppositeBitboardColor(color))&p[WhitePawnIndex] |
		GetKnightAttacks(square)&p[WhiteKnightIndex] |
		GetRookAttacks(square, occupancy)&(p[WhiteRookIndex]|p[WhiteQueenIndex]) |
		GetBishopAttacks(square, occupancy)&(p[WhiteBishopIndex]|p[WhiteQueenIndex]) |
		GetKingAttacks(square)&p[WhiteKingIndex]
}

// IsInCheck checks if the king of the given color is in check
func (b *Board) IsInCheck(color BitboardColor) bool {
	king := b.colorBitboards(color)[WhiteKingIndex]
	if king == 0 {
		return false
	}
	return b.IsSquareAttackedByColor(king.LSB(), OppositeBitboardColor(color))
}
