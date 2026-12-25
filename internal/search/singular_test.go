package search

import (
	"context"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestSingularSearchRunsAndClearsExclusions(t *testing.T) {
	t.Parallel()
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(16)
	b := testutil.MustFromFEN(t, "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10")
	result := engine.FindBestMove(context.Background(), b, movegen.White, Config{MaxDepth: 10})

	if s := result.Stats; s.SingularSearches == 0 || s.SingularExtensions == 0 {
		t.Errorf("singular searches = %d, extensions = %d, want both above zero", s.SingularSearches, s.SingularExtensions)
	}
	for ply := range engine.plies {
		if engine.plies[ply].excluded.IsValid() {
			t.Errorf("ply %d still excludes %s", ply, moveString(engine.plies[ply].excluded))
		}
	}
}

// With its only legal move left out, a node must fail low instead of
// reporting stalemate, and must not store that result for the full position.
func TestExcludingTheOnlyMoveFailsLow(t *testing.T) {
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(1)
	b := testutil.MustFromFEN(t, "7k/8/6K1/8/8/8/8/R7 b - - 0 1")
	state := engine.newSearchState(context.Background(), b, Config{})
	state.prepareStack(10)

	const ply = 2
	state.plies[ply].excluded = board.Move{From: sq(7, 7), To: sq(6, 7), Piece: board.BlackKing}
	const alpha = eval.EvaluationScore(-2000)
	if got := state.negamax(movegen.Black, 4, alpha, alpha+1, ply, false); got != alpha {
		t.Errorf("score = %d, want alpha %d", got, alpha)
	}
	if _, found := engine.transpositionTable.Probe(b.GetHash()); found {
		t.Error("the excluded search stored an entry for the full position")
	}
}

// Null move used to step past the last ply before the ply limit was checked.
func TestNegamaxStopsAtTheLastPly(t *testing.T) {
	t.Parallel()
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(1)
	b := testutil.MustFromFEN(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKB1R w KQkq - 0 1")
	state := engine.newSearchState(context.Background(), b, Config{})
	state.prepareStack(MaxSearchPly)
	state.negamax(movegen.White, 6, -20000, -19000, MaxSearchPly-1, false)
}
