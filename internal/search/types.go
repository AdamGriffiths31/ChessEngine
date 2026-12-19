package search

import (
	"context"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

// Config configures the search parameters
type Config struct {
	MaxDepth int
	// MaxTime is the hard limit; only root moves the running iteration finished survive it. Zero means none.
	MaxTime time.Duration
	// SoftTime is checked between iterations only; zero disables it.
	SoftTime time.Duration
	// SoftElapsed, when set, replaces the time since the search started in the
	// soft limit check, for a search whose clock starts later.
	SoftElapsed func() time.Duration
	// SoftNodes stops the search after the first iteration that ends past
	// this many nodes; zero disables it.
	SoftNodes int64
	// MaxNodes cancels the search once it passes this many nodes; zero
	// means none.
	MaxNodes int64

	// RepetitionHistory is the game's position hashes so far, oldest first,
	// ending with the searched position. Without it, repetition detection only
	// sees positions reached inside the search.
	RepetitionHistory []uint64
}

// Result contains the result of a search
type Result struct {
	BestMove board.Move
	Score    eval.EvaluationScore
	Stats    Stats
}

// Engine defines the interface for a chess AI engine
type Engine interface {
	FindBestMove(ctx context.Context, b *board.Board, player movegen.Player, config Config) Result

	SetEvaluator(evaluator eval.Evaluator)
}
