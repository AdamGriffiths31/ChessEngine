package search

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestTopRootMoves(t *testing.T) {
	candidate := func(file int, score eval.EvaluationScore, exact bool) rootCandidate {
		move := board.Move{From: sq(file, 1), To: sq(file, 2)}
		return rootCandidate{RootMove: RootMove{Move: move, Score: score}, exact: exact}
	}
	a, b := candidate(0, 50, true), candidate(1, 120, true)
	c, d := candidate(2, -scoreInfinity, false), candidate(3, 120, true)
	e, f := candidate(4, 10, false), candidate(5, eval.MateScore, false)
	rs := rootSearch{moves: []rootCandidate{a, b, c, d, e, f}}

	got := rs.rankMoves(3)
	if want := []rootCandidate{f, b, d, a, e, c}; !slices.Equal(rs.moves, want) {
		t.Errorf("root order = %v, want %v", rs.moves, want)
	}
	if want := []RootMove{b.RootMove, d.RootMove, a.RootMove}; !slices.Equal(got, want) {
		t.Errorf("exact moves = %v, want %v", got, want)
	}
	if limited := rs.rankMoves(1); !slices.Equal(limited, []RootMove{b.RootMove}) {
		t.Errorf("top move = %v, want %v", limited, b.RootMove)
	}
}

func TestSearchStatsMarshalJSONFields(t *testing.T) {
	s := Stats{
		NodesSearched:    12,
		Depth:            4,
		StopReason:       StopReasonDepth,
		NullCutoffs:      2,
		TotalCutoffs:     8,
		FirstMoveCutoffs: 2,
		TTProbes:         4,
		TTHits:           1,
	}
	s.CutoffsByMoveIndex[0], s.CutoffsByMoveIndex[1], s.CutoffsByMoveIndex[2] = 1, 0, 3
	s.NodesByDepth[0], s.NodesByDepth[1], s.NodesByDepth[2], s.NodesByDepth[3] = 0, 5, 0, 3

	got := marshalStats(t, s)
	for _, key := range []string{
		"nodes_searched", "depth", "time_ms", "principal_variation", "stop_reason",
		"iterations", "ebf", "tt_hit_rate", "ordering_quality", "null_move_efficiency",
		"tt_cutoffs", "first_move_cutoffs", "total_cutoffs", "null_cutoffs",
		"rfp_cutoffs", "razoring_cutoffs", "cutoffs_by_move_index", "nodes_by_depth",
	} {
		if _, ok := got[key]; !ok {
			t.Errorf("missing %q", key)
		}
	}
	if got["nodes_searched"] != float64(12) || got["depth"] != float64(4) || got["stop_reason"] != StopReasonDepth {
		t.Errorf("logged search fields = nodes %v depth %v stop %v", got["nodes_searched"], got["depth"], got["stop_reason"])
	}
	if ints, ok := jsonInts(t, got["cutoffs_by_move_index"]); !ok || !slices.Equal(ints, []int64{1, 0, 3}) {
		t.Errorf("cutoffs_by_move_index = %v, want [1 0 3]", got["cutoffs_by_move_index"])
	}
	if ints, ok := jsonInts(t, got["nodes_by_depth"]); !ok || !slices.Equal(ints, []int64{0, 5, 0, 3}) {
		t.Errorf("nodes_by_depth = %v, want [0 5 0 3]", got["nodes_by_depth"])
	}

	zero := marshalStats(t, Stats{})
	for _, key := range []string{"cutoffs_by_move_index", "nodes_by_depth", "principal_variation", "iterations", "root_moves"} {
		ints, ok := jsonInts(t, zero[key])
		if key == "principal_variation" || key == "iterations" || key == "root_moves" {
			if arr, isArr := zero[key].([]any); !isArr || len(arr) != 0 {
				t.Errorf("%s = %v, want []", key, zero[key])
			}
			continue
		}
		if !ok || len(ints) != 0 {
			t.Errorf("%s = %v, want []", key, zero[key])
		}
	}
}

func TestLoggedSearchRates(t *testing.T) {
	s := Stats{
		TTProbes: 4, TTHits: 1, NullMoves: 5, NullCutoffs: 2,
		Iterations: []Iteration{{Nodes: 10}, {Nodes: 10}, {Nodes: 40}, {Nodes: 100}},
	}
	s.recordMoveCutoff(1)
	s.recordMoveCutoff(len(s.CutoffsByMoveIndex) + 1)
	got, empty := marshalStats(t, s), marshalStats(t, Stats{})
	for key, want := range map[string]float64{"ebf": 2.5, "tt_hit_rate": 0.25, "ordering_quality": 0.5, "null_move_efficiency": 0.4} {
		if got[key] != want || empty[key] != float64(0) {
			t.Errorf("%s = %v (empty %v), want %v (empty 0)", key, got[key], empty[key], want)
		}
	}
}

func TestTableStatsPercentagesAndReset(t *testing.T) {
	tt := NewTranspositionTable(1)
	// Probes sample every hash whose low byte is zero.
	const hash = 256
	tt.Store(hash, 1, 0, EntryExact, board.Move{})
	tt.Store(hash+tt.mask+1, 1, 0, EntryExact, board.Move{})
	tt.Probe(hash)
	tt.Probe(2 * hash)
	if got := tt.Stats(); got.HitRate != 50 || got.SecondBucketRate != 50 {
		t.Errorf("expected both rates at 50%%, got %+v", got)
	}
	tt.Clear()
	if got := tt.Stats(); got != (TTStats{}) {
		t.Errorf("statistics after clear = %+v", got)
	}
}

func marshalStats(t *testing.T, s Stats) map[string]any {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	return got
}

func jsonInts(t *testing.T, v any) ([]int64, bool) {
	t.Helper()
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]int64, len(arr))
	for i, n := range arr {
		f, ok := n.(float64)
		if !ok {
			t.Fatalf("element %d = %T, want a number", i, n)
		}
		out[i] = int64(f)
	}
	return out, true
}

func TestFindBestMove_StatsAreNotCumulativeAcrossCalls(t *testing.T) {
	t.Parallel()
	cfg := Config{MaxDepth: 5}
	search := func(engine *MinimaxEngine, fen string) Result {
		b := testutil.MustFromFEN(t, fen)
		return engine.FindBestMove(context.Background(), b, movegen.SideToMove(b), cfg)
	}
	newEngine := func() *MinimaxEngine {
		engine := NewMinimaxEngine()
		engine.SetTranspositionTableSize(64)
		return engine
	}

	first, second := zobristTestFENs[0], zobristTestFENs[1]

	reused := newEngine()
	firstResult := search(reused, first)
	if firstResult.Stats.NodesSearched <= 0 {
		t.Fatalf("first search reported %d nodes, want a positive count", firstResult.Stats.NodesSearched)
	}
	reusedNodes := search(reused, second).Stats.NodesSearched
	freshNodes := search(newEngine(), second).Stats.NodesSearched

	diff := reusedNodes - freshNodes
	if diff < 0 {
		diff = -diff
	}
	if tolerance := freshNodes / 10; diff > tolerance {
		t.Fatalf("reused engine reported %d nodes, a fresh engine %d (tolerance %d); the first search used %d, so stats are bleeding across calls",
			reusedNodes, freshNodes, tolerance, firstResult.Stats.NodesSearched)
	}
}
