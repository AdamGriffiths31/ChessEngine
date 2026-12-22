package uci

import (
	"fmt"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// FromUCI parses a UCI move on b.
func FromUCI(uciMove string, b *board.Board) (board.Move, error) {
	if b == nil {
		return board.Move{}, fmt.Errorf("board cannot be nil")
	}
	if len(uciMove) < 4 || len(uciMove) > 5 {
		return board.Move{}, fmt.Errorf("invalid UCI move format: %s", uciMove)
	}

	fromSquare, err := parseUCISquare(uciMove[0:2])
	if err != nil {
		return board.Move{}, fmt.Errorf("invalid from square in UCI move %s: %w", uciMove, err)
	}

	toSquare, err := parseUCISquare(uciMove[2:4])
	if err != nil {
		return board.Move{}, fmt.Errorf("invalid to square in UCI move %s: %w", uciMove, err)
	}

	piece := b.PieceAt(fromSquare)
	if piece == board.Empty {
		return board.Move{}, fmt.Errorf("no piece at from square %s", uciMove[0:2])
	}

	captured := b.PieceAt(toSquare)

	move := board.Move{
		From:      fromSquare,
		To:        toSquare,
		Piece:     piece,
		Captured:  captured,
		Promotion: board.Empty,
		IsCapture: captured != board.Empty,
	}

	if len(uciMove) == 5 {
		move.Promotion = parsePromotionPiece(uciMove[4], piece)
	}

	move.IsCastling = isCastlingMove(move, piece)
	move.IsEnPassant = isEnPassantMove(move, piece, b)

	return move, nil
}

func parseUCISquare(uciSquare string) (board.Square, error) {
	file := int(uciSquare[0] - 'a')
	rank := int(uciSquare[1] - '1')

	if file < 0 || file > 7 || rank < 0 || rank > 7 {
		return board.Square{}, fmt.Errorf("square out of bounds: %s", uciSquare)
	}

	return board.NewSquare(file, rank), nil
}

func parsePromotionPiece(promotion byte, moving board.Piece) board.Piece {
	side := 0
	if !board.IsWhitePiece(moving) {
		side = 1
	}
	switch promotion {
	case 'n':
		return [2]board.Piece{board.WhiteKnight, board.BlackKnight}[side]
	case 'b':
		return [2]board.Piece{board.WhiteBishop, board.BlackBishop}[side]
	case 'r':
		return [2]board.Piece{board.WhiteRook, board.BlackRook}[side]
	default:
		return [2]board.Piece{board.WhiteQueen, board.BlackQueen}[side]
	}
}

func isCastlingMove(move board.Move, piece board.Piece) bool {
	delta := int(move.To.File - move.From.File)
	return (piece == board.WhiteKing || piece == board.BlackKing) &&
		move.To.Rank == move.From.Rank && (delta == 2 || delta == -2)
}

func isEnPassantMove(move board.Move, piece board.Piece, b *board.Board) bool {
	if (piece != board.WhitePawn && piece != board.BlackPawn) || move.Captured != board.Empty {
		return false
	}
	delta := int(move.To.File - move.From.File)
	if delta != 1 && delta != -1 {
		return false
	}
	target, ok := b.GetEnPassantTarget()
	return ok && move.To == target
}
