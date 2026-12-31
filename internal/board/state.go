package board

// GetCastlingRights returns the current castling rights.
func (b *Board) GetCastlingRights() CastlingRights {
	return b.castlingRights
}

// GetEnPassantTarget returns the current en passant target square if any
func (b *Board) GetEnPassantTarget() (Square, bool) {
	return b.enPassantSquare, b.hasEnPassant
}

// GetHalfMoveClock returns the current half-move clock for the 50-move rule
func (b *Board) GetHalfMoveClock() int {
	return b.halfMoveClock
}

// GetFullMoveNumber returns the current full move number
func (b *Board) GetFullMoveNumber() int {
	return b.fullMoveNumber
}

// BlackToMove reports whether Black is to move.
func (b *Board) BlackToMove() bool {
	return b.blackToMove
}

// HasEnPassantCapturer reports whether an en passant target is set and the side
// to move has a pawn next to it. Hashes only include the target in that case.
func (b *Board) HasEnPassantCapturer() bool {
	if !b.hasEnPassant {
		return false
	}
	rank, pawn := 4, WhitePawn
	if b.blackToMove {
		rank, pawn = 3, BlackPawn
	}
	file := int(b.enPassantSquare.File)
	return (file > 0 && b.GetPiece(rank, file-1) == pawn) || (file < 7 && b.GetPiece(rank, file+1) == pawn)
}

// SetBlackToMove sets whether Black is to move.
func (b *Board) SetBlackToMove(black bool) {
	b.blackToMove = black
}
