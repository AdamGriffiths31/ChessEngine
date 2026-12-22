package search

import (
	"encoding/json"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
)

const (
	// StopReasonDepth means every iteration up to Config.MaxDepth completed.
	StopReasonDepth = "depth"
	// StopReasonTime means the time budget (Config.MaxTime or the context
	// deadline) ran out.
	StopReasonTime = "time"
	// StopReasonMate means a mate in one was found, so deeper search was skipped.
	StopReasonMate = "mate"
	// StopReasonCancelled means the context was cancelled (e.g. a UCI "stop").
	StopReasonCancelled = "cancelled"
	// StopReasonNoLegalMoves means the root position has no legal moves.
	StopReasonNoLegalMoves = "no_legal_moves"
	// StopReasonBook means the move came from the opening book, with no search.
	StopReasonBook = "book"
	// StopReasonNodes means an iteration ended past Config.SoftNodes, or the
	// search was cut off at Config.MaxNodes.
	StopReasonNodes = "nodes"
)

// Iteration records one completed iterative-deepening pass.
type Iteration struct {
	Depth    int
	Score    eval.EvaluationScore // from the side to move's point of view
	BestMove board.Move
	Nodes    int64 // cumulative nodes searched when the iteration finished
	Elapsed  time.Duration

	// Times the aspiration window failed low or high before this iteration's
	// score landed inside it. Both are zero when the first window held.
	AspirationFailLows  int
	AspirationFailHighs int
}

// MaxLoggedRootMoves is how many root moves Stats.RootMoves keeps.
const MaxLoggedRootMoves = 5

// RootMove is a root move with an exact score from the last completed
// iteration. Only moves searched with a full window have one: the rest failed
// low on a null-window scout, which reports the current alpha whatever the
// move's real value, so they carry no information and are not recorded.
type RootMove struct {
	Move  board.Move
	Score eval.EvaluationScore // from the side to move's point of view
}

// Stats tracks statistics during search. The json tags name the move-log
// fields; MarshalJSON renders the fields tagged "-".
type Stats struct {
	NodesSearched      int64         `json:"nodes_searched"`
	HelperNodes        int64         `json:"helper_nodes,omitempty"` // searched by the other threads; every other field covers the main thread only
	Depth              int           `json:"depth"`
	Time               time.Duration `json:"-"`
	PrincipalVariation []board.Move  `json:"-"`
	BookMoveUsed       bool          `json:"book_move_used"`

	// Iterations lists each completed iteration in depth order; StopReason says
	// why the search ended (one of the StopReason constants).
	Iterations []Iteration `json:"-"`
	StopReason string      `json:"stop_reason"`

	// RootMoves lists the root moves with an exact score in the last completed
	// iteration, best first, at most MaxLoggedRootMoves. The chosen move is
	// always first; the others raised alpha before a better move was found.
	RootMoves []RootMove `json:"-"`

	LMRReductions int64 `json:"lmr_reductions"`
	LMRReSearches int64 `json:"lmr_re_searches"`

	NullMoves               int64 `json:"null_moves"`
	NullCutoffs             int64 `json:"null_cutoffs"`
	NullMoveZugzwangSkipped int64 `json:"null_move_zugzwang_skipped"` // side to move has no non-pawn material
	NullMoveSparseSkipped   int64 `json:"null_move_sparse_skipped"`   // NullMoveMaxPieces pieces or fewer

	QNodes           int64 `json:"q_nodes"`
	TTCutoffs        int64 `json:"tt_cutoffs"`
	FirstMoveCutoffs int64 `json:"first_move_cutoffs"`
	TotalCutoffs     int64 `json:"total_cutoffs"`
	DeltaPruned      int64 `json:"delta_pruned"`

	RFPCutoffs int64 `json:"rfp_cutoffs"`

	RazoringAttempts int64 `json:"razoring_attempts"`
	RazoringCutoffs  int64 `json:"razoring_cutoffs"`
	RazoringFailed   int64 `json:"razoring_failed"`

	SingularSearches   int64 `json:"singular_searches"`
	SingularExtensions int64 `json:"singular_extensions"`
	SingularCutoffs    int64 `json:"singular_cutoffs"`

	FutilityPrunes int64 `json:"futility_prunes"`
	LMPPrunes      int64 `json:"lmp_prunes"`

	CutoffsByMoveIndex [64]int64 `json:"-"`

	TTProbes int64 `json:"tt_probes"`
	TTHits   int64 `json:"tt_hits"`

	NodesByDepth [100]int64 `json:"-"` // nodes searched at each ply from root

	PVNodes  int64 `json:"pv_nodes"`
	CutNodes int64 `json:"cut_nodes"`
	AllNodes int64 `json:"all_nodes"`
}

// TotalNodes returns the nodes searched by all threads.
func (s *Stats) TotalNodes() int64 { return s.NodesSearched + s.HelperNodes }

// EBF returns the effective branching factor: the mean ratio of nodes searched
// by one iterative-deepening iteration to nodes searched by the one before it.
// Iteration.Nodes is cumulative, so each iteration's own cost is the difference
// from its predecessor. Iterations with no nodes of their own are skipped
// rather than treated as zero, and it returns 0 when fewer than two iterations
// qualify, never NaN or Inf.
func (s *Stats) EBF() float64 {
	var sum float64
	var count int
	var prevCumulative, prevOwn int64
	for _, it := range s.Iterations {
		own := it.Nodes - prevCumulative
		prevCumulative = it.Nodes
		if own <= 0 {
			continue
		}
		if prevOwn > 0 {
			sum += float64(own) / float64(prevOwn)
			count++
		}
		prevOwn = own
	}
	return ratio(sum, float64(count))
}

// Upper bounds count as all-nodes. The TT cutoff metric counts exact
// and lower bounds only, as in the existing move logs.
func (s *Stats) recordTTCutoff(bound EntryType) {
	switch bound {
	case EntryExact:
		s.TTCutoffs++
		s.PVNodes++
	case EntryLowerBound:
		s.TTCutoffs++
		s.CutNodes++
	case EntryUpperBound:
		s.AllNodes++
	}
}

func (s *Stats) recordMoveCutoff(moveNumber int) {
	s.TotalCutoffs++
	if moveNumber == 1 {
		s.FirstMoveCutoffs++
	}
	if moveNumber-1 < len(s.CutoffsByMoveIndex) {
		s.CutoffsByMoveIndex[moveNumber-1]++
	}
	s.CutNodes++
}

func ratio[T int64 | uint64 | float64](part, total T) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total)
}

// TTHitRate returns the fraction of probes that found an entry.
func (s *Stats) TTHitRate() float64 { return ratio(s.TTHits, s.TTProbes) }

// OrderingQuality returns the fraction of beta cutoffs on the first move.
func (s *Stats) OrderingQuality() float64 { return ratio(s.FirstMoveCutoffs, s.TotalCutoffs) }

// NullMoveEfficiency returns the fraction of null moves that caused a cutoff.
func (s *Stats) NullMoveEfficiency() float64 { return ratio(s.NullCutoffs, s.NullMoves) }

type iterationJSON struct {
	Depth     int    `json:"depth"`
	ScoreCP   int    `json:"score_cp"`
	BestMove  string `json:"best_move"`
	Nodes     int64  `json:"nodes"`
	ElapsedMS int64  `json:"elapsed_ms"`

	AspirationFailLows  int `json:"aspiration_fail_lows"`
	AspirationFailHighs int `json:"aspiration_fail_highs"`
}

type rootMoveJSON struct {
	Move    string `json:"move"`
	ScoreCP int    `json:"score_cp"`
}

// logValues preserves order and encodes empty collections as [] even for nil input.
func logValues[T, U any](items []T, convert func(T) U) []U {
	out := make([]U, len(items))
	for i, item := range items {
		out[i] = convert(item)
	}
	return out
}

func nonZeroPrefix(arr []int64) []int64 {
	n := len(arr)
	for n > 0 && arr[n-1] == 0 {
		n--
	}
	return arr[:n:n]
}

// MarshalJSON renders the counters plus the derived metrics. Moves are UCI
// strings, durations are milliseconds, empty lists are [], and NodesByDepth
// and CutoffsByMoveIndex drop their trailing zeros.
func (s Stats) MarshalJSON() ([]byte, error) {
	type counters Stats
	return json.Marshal(struct {
		*counters
		TimeMS             int64           `json:"time_ms"`
		PrincipalVariation []string        `json:"principal_variation"`
		Iterations         []iterationJSON `json:"iterations"`
		RootMoves          []rootMoveJSON  `json:"root_moves"`
		CutoffsByMoveIndex []int64         `json:"cutoffs_by_move_index"`
		NodesByDepth       []int64         `json:"nodes_by_depth"`
		EBF                float64         `json:"ebf"`
		TTHitRate          float64         `json:"tt_hit_rate"`
		OrderingQuality    float64         `json:"ordering_quality"`
		NullMoveEfficiency float64         `json:"null_move_efficiency"`
	}{
		counters:           (*counters)(&s),
		TimeMS:             s.Time.Milliseconds(),
		PrincipalVariation: logValues(s.PrincipalVariation, board.Move.UCI),
		Iterations: logValues(s.Iterations, func(it Iteration) iterationJSON {
			return iterationJSON{
				Depth: it.Depth, ScoreCP: int(it.Score), BestMove: it.BestMove.UCI(),
				Nodes: it.Nodes, ElapsedMS: it.Elapsed.Milliseconds(),
				AspirationFailLows: it.AspirationFailLows, AspirationFailHighs: it.AspirationFailHighs,
			}
		}),
		RootMoves: logValues(s.RootMoves, func(r RootMove) rootMoveJSON {
			return rootMoveJSON{Move: r.Move.UCI(), ScoreCP: int(r.Score)}
		}),
		CutoffsByMoveIndex: nonZeroPrefix(s.CutoffsByMoveIndex[:]),
		NodesByDepth:       nonZeroPrefix(s.NodesByDepth[:]),
		EBF:                s.EBF(),
		TTHitRate:          s.TTHitRate(),
		OrderingQuality:    s.OrderingQuality(),
		NullMoveEfficiency: s.NullMoveEfficiency(),
	})
}
