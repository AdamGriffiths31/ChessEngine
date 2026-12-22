package search

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

const threadsFEN = "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10"

func newThreadedEngine(threads int) *MinimaxEngine {
	engine := NewMinimaxEngine()
	engine.SetTranspositionTableSize(16)
	engine.SetThreads(threads)
	return engine
}

func TestThreadsSearchAndStop(t *testing.T) {
	t.Parallel()
	engine := newThreadedEngine(4)
	b := testutil.MustFromFEN(t, threadsFEN)

	// Reusing the engine also checks the state helpers keep between moves.
	for range 3 {
		start := time.Now()
		result := engine.FindBestMove(context.Background(), b, movegen.White, Config{MaxDepth: 99, MaxTime: 200 * time.Millisecond})
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("search took %v with a 200ms limit", elapsed)
		}
		assertLegalMove(t, b, movegen.White, result.BestMove)
		if result.Stats.HelperNodes == 0 {
			t.Error("helper threads searched no nodes")
		}
		if got := b.ToFEN(); got != threadsFEN {
			t.Fatalf("search left the board at %q", got)
		}
	}
}

func TestThreadsFindMate(t *testing.T) {
	t.Parallel()
	b := testutil.MustFromFEN(t, "6k1/5ppp/8/8/8/8/5PPP/R5K1 w - - 0 1")
	result := newThreadedEngine(4).FindBestMove(context.Background(), b, movegen.White, Config{MaxDepth: 6})
	if got := moveString(result.BestMove); got != "a1a8" {
		t.Errorf("best move = %s, want a1a8", got)
	}
}

func TestNodeLimitedSearchStaysOnOneThread(t *testing.T) {
	t.Parallel()
	search := func(threads int) Result {
		b := testutil.MustFromFEN(t, threadsFEN)
		return newThreadedEngine(threads).FindBestMove(context.Background(), b, movegen.White, Config{MaxDepth: 99, MaxNodes: 20_000})
	}
	one, four := search(1), search(4)
	if four.Stats.HelperNodes != 0 || four.Stats.NodesSearched != one.Stats.NodesSearched || four.BestMove != one.BestMove {
		t.Errorf("4 threads: %d+%d nodes, move %s; 1 thread: %d nodes, move %s",
			four.Stats.NodesSearched, four.Stats.HelperNodes, moveString(four.BestMove), one.Stats.NodesSearched, moveString(one.BestMove))
	}
}

// panicEvaluator panics only in the clones that helper threads use.
type panicEvaluator struct {
	eval.Evaluator
	helper bool
}

func (p *panicEvaluator) Evaluate(b *board.Board) eval.EvaluationScore {
	if p.helper {
		panic("test panic")
	}
	return p.Evaluator.Evaluate(b)
}

func (p *panicEvaluator) Clone() eval.Evaluator {
	return &panicEvaluator{Evaluator: eval.NewEvaluator(), helper: true}
}

func TestHelperPanicKeepsMainResult(t *testing.T) {
	t.Parallel()
	engine := newThreadedEngine(2)
	engine.SetEvaluator(&panicEvaluator{Evaluator: eval.NewEvaluator()})
	b := testutil.MustFromFEN(t, threadsFEN)
	result := engine.FindBestMove(context.Background(), b, movegen.White, Config{MaxDepth: 5})
	assertLegalMove(t, b, movegen.White, result.BestMove)
}

// A small table forces threads to overwrite each other's slots. Every entry
// carries data derived from its hash, so a mix of two writes would show.
func TestSharedTableNeverReturnsMixedEntries(t *testing.T) {
	t.Parallel()
	shared := NewTranspositionTable(1)
	shared.table, shared.mask = shared.table[:4], 3

	var wg sync.WaitGroup
	for worker := range 4 {
		tt := shared.share()
		wg.Go(func() {
			for i := range 200_000 {
				id := uint64(i*7+worker)%64 + 1
				hash := id * 0x9E3779B97F4A7C15
				move := board.Move{From: sq(int(id%8), 1), To: sq(int(id/8%8), 3), Promotion: board.Empty}
				tt.Store(hash, int(id%16), eval.EvaluationScore(-int(id)), EntryExact, move)
				if entry, found := tt.Probe(hash); found &&
					(entry.Score != eval.EvaluationScore(-int(id)) || entry.GetDepth() != int(id%16) || !sameMove(new(entry.GetMove()), &move)) {
					t.Errorf("hash %x returned another position's entry %+v", hash, entry)
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestSearchingTable(t *testing.T) {
	t.Parallel()
	table := &searchingTable{}
	move := board.Move{From: sq(4, 1), To: sq(4, 3), Promotion: board.Empty}
	// One more position than a set holds, all in the same set.
	for i := range uint64(searchingWays + 1) {
		table.add(i*searchingSets, move)
		if !table.has(i*searchingSets, move) {
			t.Errorf("position %d missing right after add", i)
		}
	}
	for i := range uint64(searchingWays + 1) {
		table.remove(i*searchingSets, move)
		if table.has(i*searchingSets, move) {
			t.Errorf("position %d still listed after remove", i)
		}
	}
}
