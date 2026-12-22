package search

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

// MaxThreads is the most threads one search may use.
const MaxThreads = 64

// evaluatorCloner is an evaluator that can give each thread its own copy.
type evaluatorCloner interface {
	Clone() eval.Evaluator
}

// SetThreads sets how many threads search each position. Above one, helper
// threads search the same position on their own boards and share only the
// transposition table and a list of the moves being searched, and the main
// thread's result is returned (Lazy SMP with deferred moves).
// Results are then not reproducible.
func (m *MinimaxEngine) SetThreads(n int) {
	m.threads = min(max(n, 1), MaxThreads)
	m.helpers = nil
}

// startHelpers starts the helper threads. The returned function stops them,
// waits for them and returns the nodes they searched; it may be called again.
//
// Node-limited searches stay on one thread, so they keep their exact limit
// and stay reproducible. So do searches without a transposition table, which
// have nothing to share, and evaluators that cannot be cloned.
func (m *MinimaxEngine) startHelpers(ctx context.Context, b *board.Board, player movegen.Player, config Config, startTime time.Time) (stop func() int64) {
	cloner, ok := m.evaluator.(evaluatorCloner)
	m.searching = nil
	if m.threads <= 1 || !ok || m.transpositionTable == nil || config.MaxNodes > 0 || config.SoftNodes > 0 {
		return func() int64 { return 0 }
	}

	for len(m.helpers) < m.threads-1 {
		helper := NewMinimaxEngine()
		helper.evaluator = cloner.Clone()
		m.helpers = append(m.helpers, helper)
	}

	m.searching = &searchingTable{}
	// Only the main thread decides when the time is used up.
	config.SoftTime = 0
	ctx, cancel := context.WithCancel(ctx)
	nodes := make([]int64, len(m.helpers))
	var wg sync.WaitGroup
	for i, helper := range m.helpers {
		helper.transpositionTable = m.transpositionTable.share()
		helper.searching = m.searching
		helper.extraReduction = (i + 1) % 2
		helperBoard := *b
		wg.Go(func() {
			// A panic here would end the process, out of reach of the
			// caller's recover. The main thread's result is still good.
			defer func() {
				if r := recover(); r != nil {
					slog.Error("helper thread panicked", "helper", i, "panic", fmt.Sprint(r), "fen", helperBoard.ToFEN())
				}
			}()
			state := helper.newSearchState(ctx, &helperBoard, config)
			// Half the helpers work one iteration ahead, so the threads
			// do not all search the same tree at the same time.
			state.depthOffset = (i + 1) % 2
			state.runIterativeDeepening(ctx, player, startTime)
			nodes[i] = state.stats.NodesSearched
		})
	}

	return func() int64 {
		cancel()
		wg.Wait()
		var total int64
		for _, n := range nodes {
			total += n
		}
		return total
	}
}
