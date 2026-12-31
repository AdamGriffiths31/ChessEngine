package search

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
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
	if got := result.BestMove.UCI(); got != "a1a8" {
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
			four.Stats.NodesSearched, four.Stats.HelperNodes, four.BestMove.UCI(), one.Stats.NodesSearched, one.BestMove.UCI())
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

// evalSpy records the positions it evaluates.
type evalSpy struct {
	eval.Evaluator
	seen map[uint64]bool
}

func (e *evalSpy) Evaluate(b *board.Board) eval.EvaluationScore {
	e.seen[b.GetHash()] = true
	return e.Evaluator.Evaluate(b)
}

// A move that another thread is searching is put off, not dropped: late move
// pruning must treat it as if it had kept its place in the move order.
func TestDeferredMovesAreStillSearched(t *testing.T) {
	t.Parallel()
	// search returns the quiet moves searched at one node while another
	// thread is searching the listed moves.
	search := func(listed ...board.Move) (moves []board.Move) {
		engine := newThreadedEngine(1)
		spy := &evalSpy{engine.evaluator, map[uint64]bool{}}
		engine.SetEvaluator(spy)
		engine.searching = &searchingTable{}
		b := testutil.MustFromFEN(t, threadsFEN)
		state := engine.newSearchState(context.Background(), b, Config{})
		state.prepareStack(10)
		for _, move := range listed {
			engine.searching.add(b.GetHash(), move)
		}
		alpha := engine.evaluator.Evaluate(b) + 300
		n := nodeInfo{
			hash: b.GetHash(), player: movegen.White, depth: 3, ply: 2,
			alpha: alpha, beta: alpha + 1, stmEval: alpha - 300, lmpLimit: 12,
		}
		state.searchMoves(&n, board.Move{})

		legal := movegen.GenerateAllMoves(b, movegen.White)
		defer movegen.ReleaseMoveList(legal)
		for _, move := range legal.Moves[:legal.Count] {
			undo, ok := state.tryMove(move, movegen.White)
			if !ok {
				continue
			}
			if spy.seen[b.GetHash()] && move.IsQuiet() {
				moves = append(moves, move)
			}
			b.UnmakeMove(undo)
		}
		return moves
	}

	want := search()
	if len(want) != 12 {
		t.Fatalf("searched %d quiet moves, want 12 so that late move pruning is reached", len(want))
	}
	for _, listed := range append([][]board.Move{want}, slices.Collect(slices.Chunk(want, 1))...) {
		if got := search(listed...); !slices.Equal(got, want) {
			t.Errorf("with %d moves put off, first %s: did not search the usual quiet moves",
				len(listed), listed[0].UCI())
		}
	}
}

func TestHelpersDoNotCallTheTimingCallback(t *testing.T) {
	t.Parallel()
	var calls atomic.Int64
	b := testutil.MustFromFEN(t, threadsFEN)
	result := newThreadedEngine(4).FindBestMove(context.Background(), b, movegen.White, Config{
		MaxDepth: 8, SoftTime: time.Hour,
		SoftElapsed: func() time.Duration { calls.Add(1); return 0 },
	})
	if got, most := calls.Load(), int64(len(result.Stats.Iterations)); got > most {
		t.Errorf("timing callback ran %d times in %d iterations of the main thread", got, most)
	}
}

func TestResizingTheTableDropsHelpers(t *testing.T) {
	t.Parallel()
	for _, sizeMB := range []int{1, 0} {
		engine := newThreadedEngine(2)
		b := testutil.MustFromFEN(t, threadsFEN)
		engine.FindBestMove(context.Background(), b, movegen.White, Config{MaxDepth: 3})
		if len(engine.helpers) == 0 {
			t.Fatal("search started no helpers")
		}
		engine.SetTranspositionTableSize(sizeMB)
		if len(engine.helpers) != 0 {
			t.Errorf("size %d MB: helpers still hold the old table", sizeMB)
		}
	}
}

// Deferred moves, and the moves after them, keep their place in the move
// order, so late move reductions are the same as without deferral.
func TestDeferredMovesKeepTheirReductions(t *testing.T) {
	t.Parallel()
	// A pawn ending where every move fails low and stores its search depth.
	const fen = "8/pp3k2/2p2p2/3p1p2/3P1P2/2P1K1P1/PP6/8 w - - 0 1"
	// search returns the depth each quiet move was searched to at one node
	// while another thread is searching the listed moves.
	search := func(listed ...board.Move) (moves []board.Move, depths []int) {
		engine := newThreadedEngine(1)
		engine.searching = &searchingTable{}
		b := testutil.MustFromFEN(t, fen)
		state := engine.newSearchState(context.Background(), b, Config{})
		state.prepareStack(20)
		for _, move := range listed {
			engine.searching.add(b.GetHash(), move)
		}
		alpha := engine.evaluator.Evaluate(b) + 100
		n := nodeInfo{
			hash: b.GetHash(), player: movegen.White, depth: 6, ply: 2,
			alpha: alpha, beta: alpha + 1, stmEval: alpha - 100,
		}
		state.searchMoves(&n, board.Move{})

		legal := movegen.GenerateAllMoves(b, movegen.White)
		defer movegen.ReleaseMoveList(legal)
		for _, move := range legal.Moves[:legal.Count] {
			undo, ok := state.tryMove(move, movegen.White)
			if !ok {
				continue
			}
			if entry, found := engine.transpositionTable.Probe(b.GetHash()); found && move.IsQuiet() {
				moves, depths = append(moves, move), append(depths, entry.GetDepth())
			}
			b.UnmakeMove(undo)
		}
		return moves, depths
	}

	moves, want := search()
	if len(want) == 0 || slices.Min(want) == slices.Max(want) {
		t.Fatalf("searched to depths %v, want some moves reduced", want)
	}
	for size := range moves {
		_, got := search(moves[:size+1]...)
		if !slices.Equal(got, want) {
			t.Errorf("with %d moves put off: searched to depths %v, want %v", size+1, got, want)
		}
	}
}
