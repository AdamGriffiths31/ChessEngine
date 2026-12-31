package search

import (
	"math"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
)

const (
	// MaxSearchPly is the number of stack frames, including the terminal ply.
	MaxSearchPly = 128
	// MateDistanceThreshold is the threshold for detecting mate distances
	MateDistanceThreshold = 1000
	// MaxGamePly is the maximum number of plies to track for repetition detection
	MaxGamePly = 1024
	// AspirationWindow is the half-width of the aspiration search window around
	// the previous iteration's score.
	AspirationWindow = 50
	// PVArrayMargin is the extra headroom added to the deepest search depth when
	// sizing the principal-variation array, to accommodate check extensions.
	PVArrayMargin = 20

	// NullMoveMaxPieces is the piece count at or below which null-move pruning
	// is skipped, since zugzwang is common there.
	NullMoveMaxPieces = 8

	noStaticEval = eval.EvaluationScore(-32001)

	scoreInfinity = eval.MateScore + 1

	allSquares = ^board.Bitboard(0)

	// FiftyMoveHalfMoves is the halfmove-clock value at which the fifty-move
	// rule makes a position drawn (50 full moves = 100 plies without a pawn
	// move or capture).
	FiftyMoveHalfMoves = 100

	// NullMoveMinDepth is the shallowest remaining depth at which null-move
	// pruning is tried.
	NullMoveMinDepth = 3
	// NullMoveReduction is the base null-move reduction.
	NullMoveReduction = 3
	// NullMoveDepthDivisor is how many plies of remaining depth add one more
	// ply of null-move reduction.
	NullMoveDepthDivisor = 3

	// QDeltaMargin is added to the stand-pat eval and the victim's value. A
	// capture is skipped when the total still falls below alpha.
	QDeltaMargin = 300
	// QDeltaPromoBonus is added to that total for promotions.
	QDeltaPromoBonus = 1200
	// QSEEPruneThreshold is the SEE below which quiescence skips a capture.
	QSEEPruneThreshold = -100
)

const (
	lmrTableDepths = 16
	lmrTableMoves  = 64
)

// LMRTable is a pre-calculated reduction table for Late Move Reductions
// Indexed by [depth][moveCount] to get reduction amount
var LMRTable [lmrTableDepths][lmrTableMoves]int

func init() {
	for depth := 1; depth < lmrTableDepths; depth++ {
		for moveCount := 1; moveCount < lmrTableMoves; moveCount++ {
			LMRTable[depth][moveCount] = int(math.Log(float64(depth)) * math.Log(float64(moveCount)) / 1.8)
		}
	}
}

// Search pruning and reduction parameters.
const (
	// LMR keeps full depth above HistoryHighThreshold, reduces by 2/3 above
	// HistoryMedThreshold and by 4/3 below HistoryLowThreshold.
	HistoryHighThreshold = 2000
	HistoryMedThreshold  = 500
	HistoryLowThreshold  = -500

	// Reverse futility pruning: in non-PV nodes up to RFPMaxDepth, fail high
	// when eval - depth*RFPMargin >= beta.
	RFPMaxDepth = 6
	RFPMargin   = 90

	// Razoring at depth 1: drop into quiescence when eval + RazoringMargin < alpha.
	RazoringMargin = 125

	// Futility pruning skips quiet moves when eval + FutilityMargins[depth]
	// cannot reach alpha. Giving-check moves are exempt.
	FutilityMaxDepth = 4

	// Late move pruning skips the remaining quiets once enough have been searched.
	LMPMaxDepth = 5

	// Singular extensions test the TT move from this depth on, when its entry
	// is at most SingularTTDepthMargin plies shallower. The bound sits
	// SingularMargin per ply of depth below the stored score. Extensions stop
	// at SingularMaxPlyFactor times the iteration depth.
	SingularMinDepth      = 7
	SingularTTDepthMargin = 3
	SingularMargin        = 2
	SingularMaxPlyFactor  = 2

	LMRMinDepth = 3
	LMRMinMoves = 4
)

// FutilityMargins is indexed by depth (index 0 unused).
var FutilityMargins = [FutilityMaxDepth + 1]eval.EvaluationScore{0, 150, 250, 350, 450}
