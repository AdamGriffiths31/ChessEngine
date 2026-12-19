package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

const stageTTHash uint64 = 0x123456789ABCDEF0

func stageMove() board.Move {
	return board.Move{
		From: board.Square{File: 4, Rank: 1},
		To:   board.Square{File: 4, Rank: 3},
	}
}

func newStateWithTT() *searchState {
	m := &searchState{MinimaxEngine: NewMinimaxEngine()}
	m.SetTranspositionTableSize(1)
	return m
}

func TestTryNullMove_Declines(t *testing.T) {
	tests := []struct {
		name         string
		fen          string
		beta         eval.EvaluationScore
		inCheck      bool
		wantZugzwang int64
		wantSparse   int64
	}{
		{"in check", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 100, true, 0, 0},
		{"beta at the mate bound", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", eval.MateScore, false, 0, 0},
		{"no non-pawn material", "6k1/8/8/8/8/8/P7/K7 w - - 0 1", 0, false, 1, 0},
		{"sparse board", "6k1/8/8/8/8/8/P7/KR6 w - - 0 1", 0, false, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &searchState{MinimaxEngine: NewMinimaxEngine()}
			b := testutil.MustFromFEN(t, tt.fen)
			m.board = b
			staticEval := m.evaluator.Evaluate(b)
			if tt.beta == eval.MateScore {
				staticEval = eval.MateScore
			}

			score, done := m.tryNullMove(&nodeInfo{player: movegen.White, depth: 5, beta: tt.beta, ply: 1, stmEval: staticEval, inCheck: tt.inCheck})

			if done || score != 0 {
				t.Errorf("tryNullMove = (%d, done=%v), want it to decline", score, done)
			}
			stats := m.stats
			if stats.NullMoves != 0 {
				t.Errorf("NullMoves = %d, want 0", stats.NullMoves)
			}
			if stats.NullMoveZugzwangSkipped != tt.wantZugzwang {
				t.Errorf("NullMoveZugzwangSkipped = %d, want %d", stats.NullMoveZugzwangSkipped, tt.wantZugzwang)
			}
			if stats.NullMoveSparseSkipped != tt.wantSparse {
				t.Errorf("NullMoveSparseSkipped = %d, want %d", stats.NullMoveSparseSkipped, tt.wantSparse)
			}
		})
	}
}

func TestTryNullMove_CutsOffWhenOpponentIsLost(t *testing.T) {
	m := &searchState{MinimaxEngine: NewMinimaxEngine()}
	b := testutil.MustFromFEN(t, "rnb1kbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	m.board = b
	staticEval := m.evaluator.Evaluate(b)

	score, done := m.tryNullMove(&nodeInfo{player: movegen.White, depth: 5, ply: 1, stmEval: staticEval})

	if !done {
		t.Fatalf("expected a null-move cutoff, got done=false (score=%d)", score)
	}
	stats := m.stats
	if stats.NullCutoffs != 1 {
		t.Errorf("NullCutoffs = %d, want 1", stats.NullCutoffs)
	}
	if stats.CutNodes != 1 {
		t.Errorf("CutNodes = %d, want 1 (a null-move cutoff is a fail-high)", stats.CutNodes)
	}
}

func TestRecordCutoff_SkipsKillerAndHistoryForCapture(t *testing.T) {
	m := newStateWithTT()
	move := stageMove()
	move.IsCapture = true
	const ply = 3
	const depth = 4

	m.recordCutoff(&nodeInfo{depth: depth, ply: ply, hash: stageTTHash}, move, 2, eval.EvaluationScore(50), nil)

	if m.plies[ply].isKillerMove(move) {
		t.Errorf("capture must not be stored as killer")
	}
	if m.historyTable.GetHistoryScore(move) != 0 {
		t.Errorf("capture history should stay 0, got %d", m.historyTable.GetHistoryScore(move))
	}
	if m.stats.TotalCutoffs != 1 {
		t.Errorf("TotalCutoffs = %d, want 1", m.stats.TotalCutoffs)
	}
	if m.stats.FirstMoveCutoffs != 0 {
		t.Errorf("FirstMoveCutoffs = %d, want 0 (legalMoveCount==2)", m.stats.FirstMoveCutoffs)
	}
}

func TestAllMovesPruned(t *testing.T) {
	for _, tc := range []struct {
		name, fen string
		depth     int
		want      eval.EvaluationScore
	}{
		{"quiet moves return alpha", "4k3/8/8/8/8/8/P7/4K3 w - - 0 1", 1, 500},
		{"capture returns stand pat", "4k3/8/8/8/8/1p6/P7/4K3 w - - 0 1", 0, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newStateWithTT()
			m.board = testutil.MustFromFEN(t, tc.fen)
			n := nodeInfo{player: movegen.White, depth: tc.depth, ply: 1, hash: stageTTHash, stmEval: 10, alpha: 500, beta: 501}
			if got := m.searchMoves(&n, board.Move{}); got != tc.want {
				t.Fatalf("score = %d, want %d", got, tc.want)
			}
			if m.stats.NodesSearched != 0 || m.board.ToFEN() != tc.fen {
				t.Fatal("expected no child searches and a restored board")
			}
			entry, stored := m.transpositionTable.Probe(n.hash)
			if tc.depth == 0 {
				if m.stats.DeltaPruned != 1 || !stored || entry.GetType() != EntryUpperBound {
					t.Error("expected one delta prune and a cached upper bound")
				}
			} else if m.stats.FutilityPrunes == 0 || stored {
				t.Error("expected quiet pruning without a terminal table entry")
			}
		})
	}
}
