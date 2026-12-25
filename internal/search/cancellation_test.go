package search

import (
	"context"
	"testing"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestCancellationResponsiveness(t *testing.T) {
	t.Parallel()
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(64)

	b := testutil.MustFromFEN(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	player := movegen.SideToMove(b)

	cfg := Config{MaxDepth: 99, MaxTime: 0}

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	result := engine.FindBestMove(ctx, b, player, cfg)
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		t.Fatalf("search did not honor cancellation promptly: elapsed=%v (budget 2s)", elapsed)
	}

	assertLegalMove(t, b, player, result.BestMove)
}

type cancelAfterEvals struct {
	eval.Evaluator
	remaining int
	cancel    context.CancelFunc
}

func (c *cancelAfterEvals) Evaluate(b *board.Board) eval.EvaluationScore {
	c.remaining--
	if c.remaining == 0 {
		c.cancel()
	}
	return c.Evaluator.Evaluate(b)
}

func TestInterruptedIterationKeepsFinishedRootMove(t *testing.T) {
	t.Parallel()
	// The window where a finished root move has proven mate but its iteration
	// has not completed is narrow, and it moves whenever move ordering changes.
	// So try several mating positions, stepping coarsely until a completed
	// iteration proves the mate, then finely through the last coarse gap.
	fens := []string{
		"8/p4P1K/rb1N2Bp/p3P3/N3R1P1/1P1k1P2/1Pbrnp2/2R2Q2 w - - 0 1",
		"r1bq1b1r/ppp4p/2n3pn/3kp3/4N3/5Q2/PPPP1PPP/R1B1KB1R w KQ - 0 1",
		"r1b1kb1r/pppp1ppp/5q2/4n3/3KP3/2N3PN/PPP4P/R1BQ1B1R b kq - 0 1",
	}

	search := func(fen string, evals int) (b *board.Board, result Result, iterationMate bool) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		engine := NewMinimaxEngine()
		engine.SetTranspositionTableSize(4)
		engine.SetEvaluator(&cancelAfterEvals{Evaluator: eval.NewEvaluator(), remaining: evals, cancel: cancel})
		b = testutil.MustFromFEN(t, fen)
		result = engine.FindBestMove(ctx, b, movegen.SideToMove(b), Config{MaxDepth: 99})
		iterations := result.Stats.Iterations
		iterationMate = len(iterations) > 0 && iterations[len(iterations)-1].Score >= eval.MateScore-MateDistanceThreshold
		return b, result, iterationMate
	}

	const coarse, fine = 2_000, 25
	for _, fen := range fens {
		for evals := 500; evals <= 200_000; evals += coarse {
			if _, _, iterationMate := search(fen, evals); !iterationMate {
				continue
			}
			for e := max(evals-coarse, 1); e < evals; e += fine {
				b, result, iterationMate := search(fen, e)
				if iterationMate || result.Score < eval.MateScore-MateDistanceThreshold {
					continue
				}
				assertLegalMove(t, b, movegen.SideToMove(b), result.BestMove)
				if pv := result.Stats.PrincipalVariation; len(pv) == 0 || pv[0] != result.BestMove {
					t.Errorf("PV %v does not start with best move %s", pv, moveString(result.BestMove))
				}
				return
			}
			break
		}
	}
	t.Fatal("no interruption point reported the mate proven by a finished root move")
}

// A node interrupted before its first move has found no legal move yet, which
// must not be stored as stalemate.
func TestCancelledNodeStoresNoDraw(t *testing.T) {
	t.Parallel()
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(1)
	b := testutil.MustFromFEN(t, "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10")
	state := engine.newSearchState(context.Background(), b, Config{})
	state.prepareStack(10)
	state.cancelled = true
	state.negamax(movegen.White, 4, -scoreInfinity, scoreInfinity, 2, false)
	if entry, found := engine.transpositionTable.Probe(b.GetHash()); found {
		t.Errorf("cancelled search stored score %d", entry.Score)
	}
}
