package board

import "github.com/AdamGriffiths31/ChessEngine/internal/eval/values"

// Piece represents a chess piece using standard FEN notation
type Piece byte

// Pieces are the FEN character for each piece, and '.' for an empty square.
const (
	Empty       Piece = '.'
	WhitePawn   Piece = 'P'
	WhiteRook   Piece = 'R'
	WhiteKnight Piece = 'N'
	WhiteBishop Piece = 'B'
	WhiteQueen  Piece = 'Q'
	WhiteKing   Piece = 'K'
	BlackPawn   Piece = 'p'
	BlackRook   Piece = 'r'
	BlackKnight Piece = 'n'
	BlackBishop Piece = 'b'
	BlackQueen  Piece = 'q'
	BlackKing   Piece = 'k'
)

// Bitboard indices for piece types
const (
	WhitePawnIndex   = 0
	WhiteRookIndex   = 1
	WhiteKnightIndex = 2
	WhiteBishopIndex = 3
	WhiteQueenIndex  = 4
	WhiteKingIndex   = 5
	BlackPawnIndex   = 6
	BlackRookIndex   = 7
	BlackKnightIndex = 8
	BlackBishopIndex = 9
	BlackQueenIndex  = 10
	BlackKingIndex   = 11
)

// Square represents a position on the chess board
type Square struct {
	File int8 // 0-7 (a-h)
	Rank int8 // 0-7 (1-8)
}

// NewSquare builds a Square from file and rank indexes.
func NewSquare(file, rank int) Square {
	return Square{File: int8(file), Rank: int8(rank)}
}

// Index returns the square's 0-63 board index.
func (s Square) Index() int {
	return FileRankToSquare(int(s.File), int(s.Rank))
}

// Board represents a chess board with piece positions and game state
type Board struct {
	castlingRights  CastlingRights
	enPassantSquare Square
	hasEnPassant    bool
	halfMoveClock   int
	fullMoveNumber  int
	blackToMove     bool

	PieceBitboards [12]Bitboard

	Mailbox [64]Piece

	WhitePieces Bitboard
	BlackPieces Bitboard
	AllPieces   Bitboard

	currentHash uint64
	hashUpdater HashUpdater

	materialScore int
	pstScore      int
	pstScoreEG    int
}

// LightSquares and DarkSquares are the masks of each square color.
const (
	LightSquares Bitboard = 0x55AA55AA55AA55AA
	DarkSquares  Bitboard = 0xAA55AA55AA55AA55
)

// NewBoard creates an empty chess board with no castling rights
func NewBoard() *Board {
	board := &Board{fullMoveNumber: 1}
	for i := range board.Mailbox {
		board.Mailbox[i] = Empty
	}
	return board
}

// GetHash returns the current zobrist hash of the board
func (b *Board) GetHash() uint64 {
	return b.currentHash
}

// SetHash sets the current zobrist hash
func (b *Board) SetHash(hash uint64) {
	b.currentHash = hash
}

// GetMaterialScore returns the incremental material score from White's perspective.
func (b *Board) GetMaterialScore() int {
	return b.materialScore
}

// GetPSTScore returns the incremental middlegame piece-square table score from White's perspective.
func (b *Board) GetPSTScore() int {
	return b.pstScore
}

// GetPSTScoreEndgame returns the incremental endgame piece-square table score from White's perspective.
func (b *Board) GetPSTScoreEndgame() int {
	return b.pstScoreEG
}

func (b *Board) updateEvalScoresForPiece(square int, oldPiece, newPiece Piece) {
	if index := int(pieceIndexes[oldPiece]); index != -1 {
		score := &pieceScores[index][square]
		b.materialScore -= int(score.material)
		b.pstScore -= int(score.pst)
		b.pstScoreEG -= int(score.pstEndgame)
	}

	if index := int(pieceIndexes[newPiece]); index != -1 {
		score := &pieceScores[index][square]
		b.materialScore += int(score.material)
		b.pstScore += int(score.pst)
		b.pstScoreEG += int(score.pstEndgame)
	}
}

// HashUpdater interface for providing zobrist key updates
type HashUpdater interface {
	GetHashDelta(b *Board, move Move, oldState State) uint64
	// GetNullMoveDelta is called before the null move changes b. It must
	// flip the side key and remove a hashed en-passant file.
	GetNullMoveDelta(b *Board) uint64
}

// State captures the board state before a move for hash calculation
type State struct {
	CastlingRights  CastlingRights
	EnPassantSquare Square
	HashedEnPassant bool
}

// GetPawnHash returns a hash of only pawn positions for pawn structure caching
func (b *Board) GetPawnHash() uint64 {
	whitePawns := b.GetPieceBitboard(WhitePawn)
	blackPawns := b.GetPieceBitboard(BlackPawn)

	return uint64(whitePawns)*17 + uint64(blackPawns)*23
}

// SetHashUpdater sets the hash updater for incremental updates
func (b *Board) SetHashUpdater(updater HashUpdater) {
	b.hashUpdater = updater
}

// GetCurrentBoardState returns the current board state for hash calculations
func (b *Board) GetCurrentBoardState() State {
	return State{
		CastlingRights:  b.castlingRights,
		EnPassantSquare: b.enPassantSquare,
		HashedEnPassant: b.hasEnPassant && b.HasEnPassantCapturer(),
	}
}

// pieceScore is a piece's signed material and PST contribution on one square.
type pieceScore struct {
	material, pst, pstEndgame int32
}

var (
	pieceIndexes = buildPieceIndexes()
	pieceScores  = buildPieceScores()
)

func buildPieceIndexes() [256]int8 {
	var indexes [256]int8
	for i := range indexes {
		indexes[i] = int8(PieceToBitboardIndex(Piece(i)))
	}
	return indexes
}

func buildPieceScores() [12][64]pieceScore {
	var scores [12][64]pieceScore
	for piece, index := range pieceIndexes {
		if index == -1 {
			continue
		}
		for square := range 64 {
			scores[index][square] = pieceScore{
				material:   int32(values.GetPieceValue(byte(piece))),
				pst:        int32(values.PositionalBonus(byte(piece), square, false)),
				pstEndgame: int32(values.PositionalBonus(byte(piece), square, true)),
			}
		}
	}
	return scores
}

// PieceToBitboardIndex returns the bitboard index for a given piece, or -1
// when it is not a piece. It stays a switch so that calls with a constant
// piece compile to a direct index.
func PieceToBitboardIndex(piece Piece) int {
	switch piece {
	case WhitePawn:
		return WhitePawnIndex
	case WhiteRook:
		return WhiteRookIndex
	case WhiteKnight:
		return WhiteKnightIndex
	case WhiteBishop:
		return WhiteBishopIndex
	case WhiteQueen:
		return WhiteQueenIndex
	case WhiteKing:
		return WhiteKingIndex
	case BlackPawn:
		return BlackPawnIndex
	case BlackRook:
		return BlackRookIndex
	case BlackKnight:
		return BlackKnightIndex
	case BlackBishop:
		return BlackBishopIndex
	case BlackQueen:
		return BlackQueenIndex
	case BlackKing:
		return BlackKingIndex
	default:
		return -1
	}
}

// GetPieceBitboard returns the bitboard for a specific piece type
func (b *Board) GetPieceBitboard(piece Piece) Bitboard {
	index := PieceToBitboardIndex(piece)
	if index == -1 {
		return 0
	}
	return b.PieceBitboards[index]
}

// GetColorBitboard returns the bitboard for all pieces of a given color
func (b *Board) GetColorBitboard(color BitboardColor) Bitboard {
	if color == BitboardWhite {
		return b.WhitePieces
	}
	return b.BlackPieces
}

// togglePiece adds a missing piece to the bitboards or removes a present one.
func (b *Board) togglePiece(square int, piece Piece) {
	squareBit := Bitboard(1) << square
	b.PieceBitboards[pieceIndexes[piece]] ^= squareBit
	if IsWhitePiece(piece) {
		b.WhitePieces ^= squareBit
	} else {
		b.BlackPieces ^= squareBit
	}
	b.AllPieces ^= squareBit
}

// PieceAt returns the piece on the given square.
func (b *Board) PieceAt(s Square) Piece {
	return b.GetPiece(int(s.Rank), int(s.File))
}

// SetPieceAt places a piece on the given square.
func (b *Board) SetPieceAt(s Square, piece Piece) {
	b.SetPiece(int(s.Rank), int(s.File), piece)
}

// GetPiece returns the piece at the specified rank and file coordinates
func (b *Board) GetPiece(rank, file int) Piece {
	if rank < 0 || rank > 7 || file < 0 || file > 7 {
		return Empty
	}

	square := rank*8 + file
	return b.Mailbox[square]
}

// SetPiece places a piece at the specified rank and file coordinates
func (b *Board) SetPiece(rank, file int, piece Piece) {
	square := rank*8 + file

	oldPiece := b.Mailbox[square]

	b.updateEvalScoresForPiece(square, oldPiece, piece)

	b.placePiece(square, oldPiece, piece)
}

func (b *Board) placePiece(square int, oldPiece, piece Piece) {
	b.Mailbox[square] = piece

	if oldPiece != Empty {
		b.togglePiece(square, oldPiece)
	}

	if piece != Empty {
		b.togglePiece(square, piece)
	}
}

// restorePiece places a piece without updating the eval scores, for unmake,
// which restores them from the undo record.
func (b *Board) restorePiece(s Square, piece Piece) {
	square := s.Index()
	b.placePiece(square, b.Mailbox[square], piece)
}
