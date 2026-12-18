package search

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestSearchStatsEBF(t *testing.T) {
	iterations := func(cumulative ...int64) []Iteration {
		its := make([]Iteration, len(cumulative))
		for i, n := range cumulative {
			its[i] = Iteration{Depth: i + 1, Nodes: n}
		}
		return its
	}

	tests := []struct {
		name string
		its  []Iteration
		want float64
	}{
		{name: "no iterations", want: 0},
		{name: "single iteration - no ratio possible", its: iterations(20), want: 0},
		{
			name: "two iterations, exact ratio",
			its:  iterations(20, 120),
			want: 5,
		},
		{
			name: "uneven ratios averaged",
			its:  iterations(20, 60, 460),
			want: 6,
		},
		{
			name: "iteration with no nodes of its own is skipped",
			its:  iterations(20, 20, 120),
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Stats{Iterations: tt.its}
			got := s.EBF()
			if math.IsNaN(got) || math.IsInf(got, 0) {
				t.Fatalf("EBF() = %v, want a finite number", got)
			}
			if got != tt.want {
				t.Errorf("EBF() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTopRootMoves(t *testing.T) {
	const unsearched = -eval.MateScore - 1
	moves := &movegen.MoveList{
		Moves: []board.Move{
			{From: sq(0, 1), To: sq(0, 2)},
			{From: sq(1, 1), To: sq(1, 2)},
			{From: sq(2, 1), To: sq(2, 2)},
			{From: sq(3, 1), To: sq(3, 2)},
			{From: sq(4, 1), To: sq(4, 2)},
		},
		Count: 5,
	}
	scores := []eval.EvaluationScore{50, 120, unsearched, 120, 10}
	exact := []bool{true, true, false, true, false}

	got := topRootMoves(moves, scores, exact, 3)

	want := []RootMove{
		{Move: moves.Moves[1], Score: 120},
		{Move: moves.Moves[3], Score: 120},
		{Move: moves.Moves[0], Score: 50},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d moves, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("rank %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestSearchStatsRatios(t *testing.T) {
	tests := []struct {
		name string
		s    Stats
		fn   func(*Stats) float64
		want float64
	}{
		{"tt_hit_rate zero probes", Stats{}, (*Stats).TTHitRate, 0},
		{"tt_hit_rate zero probes nonzero hits", Stats{TTHits: 5}, (*Stats).TTHitRate, 0},
		{"tt_hit_rate quarter", Stats{TTProbes: 200, TTHits: 50}, (*Stats).TTHitRate, 0.25},
		{"ordering_quality zero cutoffs", Stats{}, (*Stats).OrderingQuality, 0},
		{"ordering_quality zero total nonzero first", Stats{FirstMoveCutoffs: 3}, (*Stats).OrderingQuality, 0},
		{"ordering_quality perfect", Stats{FirstMoveCutoffs: 40, TotalCutoffs: 40}, (*Stats).OrderingQuality, 1},
		{"ordering_quality quarter", Stats{FirstMoveCutoffs: 10, TotalCutoffs: 40}, (*Stats).OrderingQuality, 0.25},
		{"null_move_efficiency zero attempts", Stats{}, (*Stats).NullMoveEfficiency, 0},
		{"null_move_efficiency zero attempts nonzero cutoffs", Stats{NullCutoffs: 2}, (*Stats).NullMoveEfficiency, 0},
		{"null_move_efficiency quarter", Stats{NullMoves: 8, NullCutoffs: 2}, (*Stats).NullMoveEfficiency, 0.25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fn(&tt.s)
			if math.IsNaN(got) || math.IsInf(got, 0) {
				t.Fatalf("got %v, want a finite number", got)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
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
	for _, key := range []string{"cutoffs_by_move_index", "nodes_by_depth", "principal_variation", "iterations"} {
		ints, ok := jsonInts(t, zero[key])
		if key == "principal_variation" || key == "iterations" {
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
		return engine.FindBestMove(context.Background(), b, playerFromSide(b.GetSideToMove()), cfg)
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
