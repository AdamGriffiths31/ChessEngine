package search

import (
	"context"
	"testing"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestCancellationResponsiveness(t *testing.T) {
	t.Parallel()
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(64)

	b := testutil.MustFromFEN(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	player := playerFromSide(b.GetSideToMove())

	cfg := Config{MaxDepth: 99, MaxTime: 0}

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	result := engine.FindBestMove(ctx, b, player, cfg)
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		t.Fatalf("search did not honor cancellation promptly: elapsed=%v (budget 2s)", elapsed)
	}

	assertLegalMove(t, engine, b, player, result.BestMove)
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
	// has not completed is narrow, and where it falls (or whether a position
	// has one at all) moves whenever move ordering changes. So try several
	// mating positions, stepping coarsely until a completed iteration proves
	// the mate, then finely through the last coarse gap.
	fens := []string{
		"8/p4P1K/rb1N2Bp/p3P3/N3R1P1/1P1k1P2/1Pbrnp2/2R2Q2 w - - 0 1",
		"r1bq1b1r/ppp4p/2n3pn/3kp3/4N3/5Q2/PPPP1PPP/R1B1KB1R w KQ - 0 1",
		"r1b1kb1r/pppp1ppp/5q2/4n3/3KP3/2N3PN/PPP4P/R1BQ1B1R b kq - 0 1",
	}

	search := func(fen string, evals int) (engine *MinimaxEngine, b *board.Board, result Result, iterationMate bool) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		engine = NewMinimaxEngine()
		engine.SetTranspositionTableSize(64)
		engine.SetEvaluator(&cancelAfterEvals{Evaluator: eval.NewEvaluator(), remaining: evals, cancel: cancel})
		b = testutil.MustFromFEN(t, fen)
		result = engine.FindBestMove(ctx, b, playerFromSide(b.GetSideToMove()), Config{MaxDepth: 99})
		iterations := result.Stats.Iterations
		iterationMate = len(iterations) > 0 && iterations[len(iterations)-1].Score >= eval.MateScore-MateDistanceThreshold
		return engine, b, result, iterationMate
	}

	const coarse, fine = 2_000, 25
	for _, fen := range fens {
		for evals := 500; evals <= 200_000; evals += coarse {
			if _, _, _, iterationMate := search(fen, evals); !iterationMate {
				continue
			}
			for e := max(evals-coarse, 1); e < evals; e += fine {
				engine, b, result, iterationMate := search(fen, e)
				if iterationMate || result.Score < eval.MateScore-MateDistanceThreshold {
					continue
				}
				assertLegalMove(t, engine, b, playerFromSide(b.GetSideToMove()), result.BestMove)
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
