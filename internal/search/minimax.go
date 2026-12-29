package search

import (
	"context"
	"fmt"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/book"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/nnue"
)

// searchState belongs to one FindBestMove call. Only the engine's tables
// and scratch buffers survive the search.
type searchState struct {
	*MinimaxEngine
	board     *board.Board
	config    Config
	done      <-chan struct{}
	cancelled bool
	rootDepth int
	stats     Stats

	zobristHistoryPly uint16
	repetitionRootPly uint16

	// depthOffset is how many iterations a helper thread skips at the start.
	depthOffset int
}

// MinimaxEngine implements negamax search. Opening book probing is not part of
// this engine; callers (internal/uci) consult internal/book.Prober before
// invoking FindBestMove.
type MinimaxEngine struct {
	evaluator          eval.Evaluator
	transpositionTable *TranspositionTable
	zobrist            *book.ZobristHash
	historyTable       *HistoryTable
	seeCalculator      *eval.SEECalculator
	searchStack
	zobristHistory [MaxGamePly]uint64

	threads int
	helpers []*MinimaxEngine

	// searching is shared by the threads of one search, and nil with one thread.
	searching *searchingTable
}

// NewMinimaxEngine creates a search engine that evaluates with the built-in network.
func NewMinimaxEngine() *MinimaxEngine {
	return &MinimaxEngine{
		evaluator:     nnue.NewDefaultEvaluator(),
		zobrist:       book.GetPolyglotHash(),
		historyTable:  &HistoryTable{},
		seeCalculator: &eval.SEECalculator{},
	}
}

func (m *searchState) tryMove(move board.Move, player movegen.Player) (undo board.MoveUndo, ok bool) {
	b := m.board

	undo, err := b.MakeMoveWithUndo(move)
	if err != nil {
		panic(fmt.Sprintf("search: movegen produced an unplayable move %+v (player=%v) at FEN %q: %v", move, player, b.ToFEN(), err))
	}

	if movegen.IsKingInCheck(b, player) {
		b.UnmakeMove(undo)
		return undo, false
	}

	return undo, true
}

// FindBestMove searches for the best move.
func (m *MinimaxEngine) FindBestMove(ctx context.Context, b *board.Board, player movegen.Player, config Config) Result {
	if config.MaxTime > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, config.MaxTime)
		defer cancel()
	}

	startTime := time.Now()

	if m.transpositionTable != nil {
		m.transpositionTable.IncrementAge()
	}

	stopHelpers := m.startHelpers(ctx, b, player, config, startTime)
	defer stopHelpers()

	state := m.newSearchState(ctx, b, config)
	result := state.runIterativeDeepening(ctx, player, startTime)
	result.Stats.HelperNodes = stopHelpers()
	result.Stats.Time = time.Since(startTime)
	return result
}

func (m *MinimaxEngine) newSearchState(ctx context.Context, b *board.Board, config Config) *searchState {
	state := &searchState{MinimaxEngine: m, board: b, config: config, done: ctx.Done()}

	b.SetHashUpdater(m)
	b.SetHash(m.zobrist.HashPosition(b))

	history := config.RepetitionHistory
	if len(history) == 0 {
		history = []uint64{b.GetHash()}
	}
	state.seedRepetitionHistory(history)
	m.historyTable.Age()
	return state
}

// SetEvaluator sets the position evaluator
func (m *MinimaxEngine) SetEvaluator(eval eval.Evaluator) {
	m.evaluator = eval
	m.helpers = nil
}

// SetTranspositionTableSize initializes the transposition table with the given size in MB
func (m *MinimaxEngine) SetTranspositionTableSize(sizeMB int) {
	// The helpers still refer to the old table.
	m.helpers = nil
	if sizeMB <= 0 {
		m.transpositionTable = nil
		return
	}
	m.transpositionTable = NewTranspositionTable(sizeMB)
}

// TranspositionTableEntries returns the allocated entry count, or 0 when no table is set.
func (m *MinimaxEngine) TranspositionTableEntries() int {
	if m.transpositionTable == nil {
		return 0
	}
	return len(m.transpositionTable.table)
}

// TTStats returns aggregated transposition table statistics if a
// transposition table is configured; otherwise it returns the zero value.
func (m *MinimaxEngine) TTStats() TTStats {
	if m.transpositionTable != nil {
		return m.transpositionTable.Stats()
	}
	return TTStats{}
}

// ClearSearchState resets tables and buffers shared across searches.
func (m *MinimaxEngine) ClearSearchState() {
	m.searchStack = searchStack{}

	if m.transpositionTable != nil {
		m.transpositionTable.Clear()
	}
	m.historyTable.Clear()
	m.helpers = nil
}
