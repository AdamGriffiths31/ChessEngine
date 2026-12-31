package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestQuiescenceStopsBeyondTheLastBufferPly(t *testing.T) {
	m := &searchState{MinimaxEngine: NewMinimaxEngine()}
	b := testutil.MustFromFEN(t, "4k3/1p2p2p/8/8/4Q3/8/8/4K3 b - - 0 1")
	m.board = b

	got := m.quiescence(movegen.Black, -scoreInfinity, scoreInfinity, MaxSearchPly)

	if want := -m.evaluator.Evaluate(b); got != want {
		t.Errorf("quiescence at ply %d = %d, want static eval %d", MaxSearchPly, got, want)
	}
}
