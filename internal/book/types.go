// Package book provides chess opening book functionality with Polyglot format support.
package book

import (
	"errors"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// BookMoveLimit is the last full-move number on which the engine consults the
// opening book; past this point it always searches instead.
const BookMoveLimit = 10

var (
	// ErrPositionNotFound means the position has no entry in the book.
	ErrPositionNotFound = errors.New("position not found in opening book")
	// ErrInvalidBookFile means the file is not a valid, hash-sorted Polyglot book.
	ErrInvalidBookFile = errors.New("invalid opening book file format")
	// ErrBookNotLoaded means a lookup was attempted before a book was loaded.
	ErrBookNotLoaded = errors.New("opening book not loaded")
)

// Move represents a move from an opening book with associated metadata
type Move struct {
	Move board.Move

	Weight uint16
}

// PolyglotEntry represents a single entry in a Polyglot opening book file
type PolyglotEntry struct {
	Hash uint64

	Move uint16

	Weight uint16
}
