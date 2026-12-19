package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// GetHashDelta implements the board.HashUpdater interface to calculate incremental hash updates.
func (m *MinimaxEngine) GetHashDelta(b *board.Board, move board.Move, oldState board.State) uint64 {
	var hashDelta uint64

	hashDelta ^= m.zobrist.GetSideKey()

	fromSquare := move.From.Index()
	toSquare := move.To.Index()

	if move.Piece != board.Empty {
		hashDelta ^= m.zobrist.GetPieceKey(move.Piece, fromSquare)
	}

	var destPiece board.Piece
	if move.Promotion != board.Empty {
		destPiece = move.Promotion
	} else {
		destPiece = move.Piece
	}
	if destPiece != board.Empty {
		hashDelta ^= m.zobrist.GetPieceKey(destPiece, toSquare)
	}

	if move.IsCapture && move.Captured != board.Empty {
		captureSquare := toSquare
		if move.IsEnPassant {
			captureSquare = move.EnPassantCapturedSquare().Index()
		}
		hashDelta ^= m.zobrist.GetPieceKey(move.Captured, captureSquare)
	}

	if move.IsCastling {
		var rookFrom, rookTo int
		rankBase := int(move.From.Rank) * 8
		switch move.To.File {
		case 6:
			rookFrom = rankBase + 7
			rookTo = rankBase + 5
		case 2:
			rookFrom = rankBase
			rookTo = rankBase + 3
		}

		var rook board.Piece
		if move.From.Rank == 0 {
			rook = board.WhiteRook
		} else {
			rook = board.BlackRook
		}
		hashDelta ^= m.zobrist.GetPieceKey(rook, rookFrom) ^ m.zobrist.GetPieceKey(rook, rookTo)
	}

	hashDelta ^= m.zobrist.GetCastlingKey(oldState.CastlingRights ^ b.GetCastlingRights())

	if oldState.HasEnPassant && hadAdjacentCapturingPawnBeforeMove(b, move, oldState.EnPassantSquare, oldState.BlackToMove) {
		hashDelta ^= m.zobrist.GetEnPassantKey(oldState.EnPassantSquare.File)
	}
	if b.HasEnPassantCapturer() {
		newEP, _ := b.GetEnPassantTarget()
		hashDelta ^= m.zobrist.GetEnPassantKey(newEP.File)
	}

	return hashDelta
}

// GetNullMoveDelta implements board.HashUpdater.
func (m *MinimaxEngine) GetNullMoveDelta(b *board.Board) uint64 {
	delta := m.zobrist.GetSideKey()
	if b.HasEnPassantCapturer() {
		ep, _ := b.GetEnPassantTarget()
		delta ^= m.zobrist.GetEnPassantKey(ep.File)
	}
	return delta
}

func hadAdjacentCapturingPawnBeforeMove(b *board.Board, move board.Move, epTarget board.Square, blackToMove bool) bool {
	pawnRank, pawnPiece := board.EnPassantCapturer(blackToMove)

	for _, df := range []int{-1, 1} {
		adjFile := int(epTarget.File) + df
		if adjFile >= 0 && adjFile < 8 {
			if pieceBeforeMove(b, move, board.NewSquare(adjFile, pawnRank)) == pawnPiece {
				return true
			}
		}
	}

	return false
}

func pieceBeforeMove(b *board.Board, move board.Move, square board.Square) board.Piece {
	if square == move.From {
		return move.Piece
	}
	if square == move.To {
		if move.IsCapture && !move.IsEnPassant {
			return move.Captured
		}
		return board.Empty
	}
	if move.IsEnPassant && square == move.EnPassantCapturedSquare() {
		return move.Captured
	}
	return b.PieceAt(square)
}
