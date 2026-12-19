package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// GetHashDelta implements the board.HashUpdater interface to calculate incremental hash updates.
func (m *MinimaxEngine) GetHashDelta(b *board.Board, move board.Move, oldState board.State) uint64 {
	// A real move also flips the side key and toggles the new en passant file.
	hashDelta := m.GetNullMoveDelta(b)

	fromSquare := move.From.Index()
	toSquare := move.To.Index()

	if move.Piece != board.Empty {
		hashDelta ^= m.zobrist.GetPieceKey(move.Piece, fromSquare)
	}

	destPiece := move.Piece
	if move.Promotion != board.Empty {
		destPiece = move.Promotion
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
		rank := int(move.From.Rank)
		from, to := board.NewSquare(0, rank), board.NewSquare(3, rank)
		if move.To.File == 6 {
			from, to = board.NewSquare(7, rank), board.NewSquare(5, rank)
		}
		rook := b.PieceAt(to)
		hashDelta ^= m.zobrist.GetPieceKey(rook, from.Index()) ^ m.zobrist.GetPieceKey(rook, to.Index())
	}

	hashDelta ^= m.zobrist.GetCastlingKey(oldState.CastlingRights ^ b.GetCastlingRights())

	if oldState.HashedEnPassant {
		hashDelta ^= m.zobrist.GetEnPassantKey(oldState.EnPassantSquare.File)
	}
	return hashDelta
}

// GetNullMoveDelta implements board.HashUpdater.
func (m *MinimaxEngine) GetNullMoveDelta(b *board.Board) uint64 {
	delta := m.zobrist.GetSideKey()
	if ep, ok := b.GetEnPassantTarget(); ok && b.HasEnPassantCapturer() {
		delta ^= m.zobrist.GetEnPassantKey(ep.File)
	}
	return delta
}
