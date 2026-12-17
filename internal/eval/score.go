// Package eval provides chess position evaluation types and interfaces.
package eval

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

type EvaluationScore int16

const (
	MateScore EvaluationScore = 30000
	DrawScore EvaluationScore = 0
)

// Evaluator defines the interface for position evaluation
type Evaluator interface {
	// Evaluate returns the score for the position from White's perspective
	// Positive = good for White, Negative = good for Black
	Evaluate(b *board.Board) EvaluationScore
}
