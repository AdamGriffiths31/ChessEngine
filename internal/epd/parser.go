// Package epd provides functionality for parsing and handling Extended Position Description (EPD) format.
package epd

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// ErrEmptyOrComment is returned for a blank or '#' comment line.
var ErrEmptyOrComment = errors.New("empty or comment line")

// MoveScore represents a move and its point value
type MoveScore struct {
	Move   string
	Points int
}

// Position represents a single EPD position with annotations
type Position struct {
	Board      *board.Board
	BestMove   string // Best move in algebraic notation (e.g., "Nf3", "e1g1")
	AvoidMove  string
	Comment    string
	ID         string
	MoveScores []MoveScore // All moves with their point values from c0 annotation
}

// ParseEPD parses a single EPD line and returns a Position
func ParseEPD(epdLine string) (*Position, error) {
	epdLine = strings.TrimSpace(epdLine)
	if epdLine == "" || strings.HasPrefix(epdLine, "#") {
		return nil, ErrEmptyOrComment
	}

	// EPD format can be:
	// 1. position side castling enpassant [annotations] (STS format)
	// 2. position side castling enpassant halfmove fullmove [annotations] (full FEN format)
	parts := strings.Fields(epdLine)
	if len(parts) < 4 {
		return nil, fmt.Errorf("invalid EPD format: insufficient fields")
	}

	var fenParts []string
	var annotationStart int

	if len(parts) >= 6 {
		if isNumeric(parts[4]) && isNumeric(parts[5]) {
			fenParts = parts[:6]
			annotationStart = 6
		} else {
			fenParts = parts[:4]
			annotationStart = 4
		}
	} else {
		fenParts = parts[:4]
		annotationStart = 4
	}

	var fen string
	if len(fenParts) == 4 {
		fen = strings.Join(fenParts, " ") + " 0 1"
	} else {
		fen = strings.Join(fenParts, " ")
	}

	board, err := board.FromFEN(fen)
	if err != nil {
		return nil, fmt.Errorf("failed to parse FEN: %w", err)
	}

	position := &Position{
		Board: board,
	}

	if len(parts) > annotationStart {
		annotationParts := parts[annotationStart:]
		annotationStr := strings.Join(annotationParts, " ")

		position = parseAnnotations(position, annotationStr)
	}

	return position, nil
}

func parseAnnotations(position *Position, annotationStr string) *Position {
	annotations := strings.Split(annotationStr, ";")

	for _, annotation := range annotations {
		annotation = strings.TrimSpace(annotation)
		if annotation == "" {
			continue
		}

		annotParts := strings.Fields(annotation)
		if len(annotParts) < 2 {
			continue
		}

		switch annotParts[0] {
		case "bm":
			position.BestMove = annotParts[1]

		case "am":
			position.AvoidMove = annotParts[1]

		case "c0":
			comment := strings.Join(annotParts[1:], " ")
			comment = strings.Trim(comment, "\"")
			position.Comment = comment

			position.MoveScores = parseMoveScores(comment)

		case "id":
			id := strings.Join(annotParts[1:], " ")
			id = strings.Trim(id, "\"")
			position.ID = id
		}
	}

	return position
}

// ParseEPDFile parses an entire EPD file and returns a slice of Position structs
func ParseEPDFile(content string) ([]*Position, error) {
	lines := strings.Split(content, "\n")
	positions := make([]*Position, 0, len(lines))

	for lineNum, line := range lines {
		position, err := ParseEPD(line)
		if err != nil {
			if errors.Is(err, ErrEmptyOrComment) {
				continue
			}
			return nil, fmt.Errorf("error parsing line %d: %w", lineNum+1, err)
		}
		positions = append(positions, position)
	}

	return positions, nil
}

var moveScorePattern = regexp.MustCompile(`([A-Za-z0-9+=-]+)=(\d+)`)

// parseMoveScores parses move scores from STS c0 comments like "Ba7=10, Qf6+=3, a5=3, h5=5"
func parseMoveScores(comment string) []MoveScore {
	var moveScores []MoveScore

	matches := moveScorePattern.FindAllStringSubmatch(comment, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			move := strings.TrimSuffix(match[1], "+")
			if points, err := strconv.Atoi(match[2]); err == nil {
				moveScores = append(moveScores, MoveScore{
					Move:   move,
					Points: points,
				})
			}
		}
	}

	return moveScores
}

func isNumeric(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
