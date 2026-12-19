package book

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

var polyglotZobrist ZobristHash

func init() {
	for piece := range 12 {
		for square := range 64 {
			polyglotZobrist.pieceKeys[square][piece] = random64Poly[piece*64+square]
		}
	}
	for rights := range polyglotZobrist.castleKeys {
		for bit := range 4 {
			if rights&(1<<bit) != 0 {
				polyglotZobrist.castleKeys[rights] ^= random64Poly[768+bit]
			}
		}
	}
	copy(polyglotZobrist.enPassantKeys[:], random64Poly[772:])
	polyglotZobrist.sideKey = random64Poly[780]
}

// ZobristHash generates a Zobrist hash for a chess position
// Compatible with Polyglot opening book format
type ZobristHash struct {
	pieceKeys     [64][12]uint64
	castleKeys    [16]uint64
	enPassantKeys [8]uint64
	sideKey       uint64
}

// GetPolyglotHash returns the Zobrist hash instance for Polyglot compatibility
func GetPolyglotHash() *ZobristHash {
	return &polyglotZobrist
}

// HashPosition generates a Zobrist hash for the given board position
// Compatible with standard Polyglot opening book format
func (zh *ZobristHash) HashPosition(b *board.Board) uint64 {
	var hash uint64

	for square, piece := range &b.Mailbox {
		if piece != board.Empty {
			hash ^= zh.GetPieceKey(piece, square)
		}
	}

	hash ^= zh.GetCastlingKey(b.GetCastlingRights())

	if b.HasEnPassantCapturer() {
		ep, _ := b.GetEnPassantTarget()
		hash ^= zh.enPassantKeys[ep.File]
	}

	if !b.BlackToMove() {
		hash ^= zh.sideKey
	}

	return hash
}

// polyglotPieceIndex maps a piece to its Polyglot key index, in the official
// order BP WP BN WN BB WB BR WR BQ WQ BK WK.
var polyglotPieceIndex = func() (index [256]uint8) {
	for i, piece := range []board.Piece{
		board.BlackPawn, board.WhitePawn, board.BlackKnight, board.WhiteKnight,
		board.BlackBishop, board.WhiteBishop, board.BlackRook, board.WhiteRook,
		board.BlackQueen, board.WhiteQueen, board.BlackKing, board.WhiteKing,
	} {
		index[piece] = uint8(i)
	}
	return index
}()

// GetSideKey returns the zobrist key for side to move
func (zh *ZobristHash) GetSideKey() uint64 {
	return zh.sideKey
}

// GetPieceKey returns the zobrist key for piece on square.
func (zh *ZobristHash) GetPieceKey(piece board.Piece, square int) uint64 {
	return zh.pieceKeys[square][polyglotPieceIndex[piece]]
}

// GetCastlingKey returns the XOR of the Polyglot keys for each right in
// rights, so GetCastlingKey(old^new) is the hash delta between two sets.
func (zh *ZobristHash) GetCastlingKey(rights board.CastlingRights) uint64 {
	return zh.castleKeys[rights&15]
}

// GetEnPassantKey returns the zobrist key for en passant file
func (zh *ZobristHash) GetEnPassantKey(file int8) uint64 {
	return zh.enPassantKeys[file]
}
