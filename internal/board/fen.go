package board

import (
	"errors"
	"strconv"
	"strings"
)

// StartFEN is the standard initial position.
const StartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

// FromFEN creates a new board from FEN (Forsyth-Edwards Notation) string
func FromFEN(fen string) (*Board, error) {
	if fen == "" {
		return nil, errors.New("invalid FEN: missing board position")
	}

	parts := strings.Split(fen, " ")
	boardPart := parts[0]
	ranks := strings.Split(boardPart, "/")

	if len(ranks) != 8 {
		return nil, errors.New("invalid FEN: must have exactly 8 ranks")
	}

	board := NewBoard()

	for rankIndex, rankStr := range ranks {
		actualRank := 7 - rankIndex
		file := 0
		for _, char := range rankStr {
			if file >= 8 {
				return nil, errors.New("invalid FEN: too many files in rank")
			}

			if char >= '1' && char <= '8' {
				file += int(char - '0')
				if file > 8 {
					return nil, errors.New("invalid FEN: too many files in rank")
				}
			} else {
				piece := Piece(char)
				if char > 0xFF || pieceIndexes[piece] < 0 {
					return nil, errors.New("invalid FEN: invalid piece character")
				}
				board.SetPiece(actualRank, file, piece)
				file++
			}
		}

		if file != 8 {
			return nil, errors.New("invalid FEN: incorrect number of files in rank")
		}
	}

	if len(parts) >= 2 {
		board.blackToMove = parts[1] == "b"
	}
	if len(parts) >= 3 {
		board.castlingRights = ParseCastlingRights(parts[2])
	}
	if len(parts) >= 4 {
		enPassantStr := parts[3]
		if enPassantStr != "-" {
			if len(enPassantStr) != 2 {
				return nil, errors.New("invalid FEN: invalid en passant square")
			}
			file := int(enPassantStr[0] - 'a')
			rank := int(enPassantStr[1] - '1')
			if file < 0 || file > 7 || (rank != 2 && rank != 5) {
				return nil, errors.New("invalid FEN: invalid en passant square")
			}
			board.enPassantSquare = NewSquare(file, rank)
			board.hasEnPassant = true
		}
	}
	if len(parts) >= 5 {
		if halfMove, err := strconv.Atoi(parts[4]); err == nil {
			board.halfMoveClock = halfMove
		}
	}
	if len(parts) >= 6 {
		if fullMove, err := strconv.Atoi(parts[5]); err == nil {
			board.fullMoveNumber = fullMove
		}
	}

	board.InitializeEvalScoresFromPosition()

	return board, nil
}
