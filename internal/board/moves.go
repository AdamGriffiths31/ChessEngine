package board

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Move represents a chess move with all necessary information
type Move struct {
	From        Square
	To          Square
	Piece       Piece
	Captured    Piece
	Promotion   Piece
	IsCapture   bool
	IsCastling  bool
	IsEnPassant bool
}

// HasPromotion reports whether m promotes.
func (m Move) HasPromotion() bool {
	return m.Promotion != Empty && m.Promotion != 0
}

// IsQuiet reports whether m is neither a capture nor a promotion.
func (m Move) IsQuiet() bool {
	return !m.IsCapture && !m.HasPromotion()
}

// EnPassantCapturedSquare returns the square of the pawn an en passant move captures.
func (m Move) EnPassantCapturedSquare() Square {
	return Square{File: m.To.File, Rank: m.From.Rank}
}

// CastlingRookSquares returns the squares the rook leaves and lands on in a castling move.
func (m Move) CastlingRookSquares() (from, to Square) {
	if m.To.File == 6 {
		return Square{File: 7, Rank: m.From.Rank}, Square{File: 5, Rank: m.From.Rank}
	}
	return Square{File: 0, Rank: m.From.Rank}, Square{File: 3, Rank: m.From.Rank}
}

// IsValid reports whether m looks like a plausible, non-degenerate move.
func (m Move) IsValid() bool {
	return m.onBoard() && m.From != m.To
}

func (m Move) onBoard() bool {
	return m.From.File >= 0 && m.From.File <= 7 && m.From.Rank >= 0 && m.From.Rank <= 7 &&
		m.To.File >= 0 && m.To.File <= 7 && m.To.Rank >= 0 && m.To.Rank <= 7
}

// UCI returns the move in UCI notation (e.g. "e2e4", "e7e8q"), or "0000" when
// a square is off the board.
func (m Move) UCI() string {
	if !m.onBoard() {
		return "0000"
	}
	uciMove := m.From.String() + m.To.String()
	if m.HasPromotion() {
		uciMove += strings.ToLower(string(m.Promotion))
	}
	return uciMove
}

// MoveUndo stores the state needed to undo a move
type MoveUndo struct {
	Move            Move
	CapturedPiece   Piece
	CastlingRights  CastlingRights
	EnPassantSquare Square
	HasEnPassant    bool
	HalfMoveClock   int
	FullMoveNumber  int
	BlackToMove     bool
	Hash            uint64
	MaterialScore   int
	PSTScore        int
	PSTScoreEG      int
}

func (s Square) String() string {
	return string(rune('a'+s.File)) + string(rune('1'+s.Rank))
}

// MakeMoveWithUndo makes a move and returns undo information
func (b *Board) MakeMoveWithUndo(move Move) (MoveUndo, error) {
	move.Piece = b.PieceAt(move.From)

	var capturedPiece Piece
	if move.IsEnPassant {
		capturedPiece = b.PieceAt(move.EnPassantCapturedSquare())
	} else {
		capturedPiece = b.PieceAt(move.To)
	}

	undo := MoveUndo{
		Move:            move,
		CapturedPiece:   capturedPiece,
		CastlingRights:  b.castlingRights,
		EnPassantSquare: b.enPassantSquare,
		HasEnPassant:    b.hasEnPassant,
		HalfMoveClock:   b.halfMoveClock,
		FullMoveNumber:  b.fullMoveNumber,
		BlackToMove:     b.blackToMove,
		Hash:            b.GetHash(),
		MaterialScore:   b.materialScore,
		PSTScore:        b.pstScore,
		PSTScoreEG:      b.pstScoreEG,
	}

	oldState := b.GetCurrentBoardState()

	err := b.MakeMove(move)

	if b.hashUpdater != nil && err == nil {
		hashDelta := b.hashUpdater.GetHashDelta(b, move, oldState)
		b.currentHash ^= hashDelta
	}

	return undo, err
}

// MakeNullMove makes a null move (passes the turn) and returns undo information
func (b *Board) MakeNullMove() MoveUndo {
	undo := MoveUndo{
		CastlingRights:  b.castlingRights,
		EnPassantSquare: b.enPassantSquare,
		HasEnPassant:    b.hasEnPassant,
		HalfMoveClock:   b.halfMoveClock,
		FullMoveNumber:  b.fullMoveNumber,
		BlackToMove:     b.blackToMove,
		Hash:            b.GetHash(),
	}

	b.halfMoveClock++

	if b.hashUpdater != nil {
		b.currentHash ^= b.hashUpdater.GetNullMoveDelta(b)
	}

	if b.blackToMove {
		b.fullMoveNumber++
	}
	b.blackToMove = !b.blackToMove

	b.hasEnPassant = false

	return undo
}

// UnmakeNullMove reverses a null move using the stored undo information
func (b *Board) UnmakeNullMove(undo MoveUndo) {
	b.castlingRights = undo.CastlingRights
	b.enPassantSquare = undo.EnPassantSquare
	b.hasEnPassant = undo.HasEnPassant
	b.halfMoveClock = undo.HalfMoveClock
	b.fullMoveNumber = undo.FullMoveNumber
	b.blackToMove = undo.BlackToMove

	b.SetHash(undo.Hash)
}

// MakeMove executes a chess move on the board, updating the position
func (b *Board) MakeMove(move Move) error {
	piece := b.PieceAt(move.From)
	if piece == Empty {
		return errors.New("no piece at from square")
	}

	capturedPiece := b.PieceAt(move.To)

	b.SetPieceAt(move.From, Empty)

	if move.Promotion != Empty && move.Promotion != 0 {
		b.SetPieceAt(move.To, move.Promotion)
	} else {
		b.SetPieceAt(move.To, piece)
	}

	if move.IsCastling {
		rookFrom, rookTo := move.CastlingRookSquares()
		rook := b.PieceAt(rookFrom)
		b.SetPieceAt(rookFrom, Empty)
		b.SetPieceAt(rookTo, rook)
	}

	if move.IsEnPassant {
		b.SetPieceAt(move.EnPassantCapturedSquare(), Empty)
	}

	b.updateGameState(move, piece, capturedPiece)

	return nil
}

func (b *Board) updateGameState(move Move, piece Piece, capturedPiece Piece) {
	if b.blackToMove {
		b.fullMoveNumber++
	}
	b.blackToMove = !b.blackToMove

	if piece == WhitePawn || piece == BlackPawn || capturedPiece != Empty || move.IsEnPassant {
		b.halfMoveClock = 0
	} else {
		b.halfMoveClock++
	}

	b.castlingRights &^= castlingRightsLost[move.From.Index()] | castlingRightsLost[move.To.Index()]

	b.updateEnPassantTarget(move, piece)
}

// castlingRightsLost holds the rights that end when a piece leaves or lands on
// a king or rook home square, which covers a rook being captured there.
var castlingRightsLost = [64]CastlingRights{
	A1: WhiteQueenside, E1: WhiteKingside | WhiteQueenside, H1: WhiteKingside,
	A8: BlackQueenside, E8: BlackKingside | BlackQueenside, H8: BlackKingside,
}

func (b *Board) updateEnPassantTarget(move Move, piece Piece) {
	b.hasEnPassant = false

	if piece == WhitePawn && move.From.Rank == 1 && move.To.Rank == 3 {
		b.enPassantSquare = Square{File: move.From.File, Rank: 2}
		b.hasEnPassant = true
	} else if piece == BlackPawn && move.From.Rank == 6 && move.To.Rank == 4 {
		b.enPassantSquare = Square{File: move.From.File, Rank: 5}
		b.hasEnPassant = true
	}
}

// UnmakeMove reverses a move using the undo information
func (b *Board) UnmakeMove(undo MoveUndo) {
	move := undo.Move

	if move.IsCastling {
		rookFrom, rookTo := move.CastlingRookSquares()
		rook := b.PieceAt(rookTo)
		b.restorePiece(rookTo, Empty)
		b.restorePiece(rookFrom, rook)
	}

	b.restorePiece(move.From, move.Piece)

	if move.IsEnPassant {
		b.restorePiece(move.To, Empty)
		b.restorePiece(move.EnPassantCapturedSquare(), undo.CapturedPiece)
	} else {
		b.restorePiece(move.To, undo.CapturedPiece)
	}

	b.UnmakeNullMove(undo) // restores everything but the pieces and their scores
	b.materialScore = undo.MaterialScore
	b.pstScore = undo.PSTScore
	b.pstScoreEG = undo.PSTScoreEG
}

// ToFEN converts the board position to FEN (Forsyth-Edwards Notation) string
func (b *Board) ToFEN() string {
	var fen strings.Builder

	for rankIndex := range 8 {
		rank := 7 - rankIndex
		emptyCount := 0

		for file := range 8 {
			piece := b.GetPiece(rank, file)

			if piece == Empty {
				emptyCount++
			} else {
				if emptyCount > 0 {
					fen.WriteString(strconv.Itoa(emptyCount))
					emptyCount = 0
				}
				fen.WriteRune(rune(piece))
			}
		}

		if emptyCount > 0 {
			fen.WriteString(strconv.Itoa(emptyCount))
		}

		if rankIndex < 7 {
			fen.WriteString("/")
		}
	}

	side, enPassant := "w", "-"
	if b.blackToMove {
		side = "b"
	}
	if b.hasEnPassant {
		enPassant = b.enPassantSquare.String()
	}
	fmt.Fprintf(&fen, " %s %s %s %d %d", side, b.castlingRights, enPassant, b.halfMoveClock, b.fullMoveNumber)

	return fen.String()
}
