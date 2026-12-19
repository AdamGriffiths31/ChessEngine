package search

import (
	"slices"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func pvMove(file int) board.Move {
	return board.Move{
		From: board.Square{File: 0, Rank: 1},
		To:   board.NewSquare(file, 3),
	}
}

func TestSearchStack_StoresAndPropagatesLine(t *testing.T) {
	var pt searchStack
	pt.prepareStack(10)
	a, b, c := pvMove(4), pvMove(5), pvMove(6)

	pt.storePV(2, c)
	pt.storePV(1, b)
	pt.storePV(0, a)

	for ply, want := range [][]board.Move{{a, b, c}, {b, c}, {c}} {
		if got := pt.plies[ply].pv; !slices.Equal(got, want) {
			t.Errorf("PV at ply %d = %v, want %v", ply, got, want)
		}
	}
}

func TestSearchStack_TruncatesAtRowCapacity(t *testing.T) {
	var pt searchStack
	pt.plies[0].pv = make([]board.Move, 0, 2)
	c, d := pvMove(6), pvMove(7)
	pt.plies[1].pv = append(pt.plies[1].pv, c, d)

	b := pvMove(5)
	pt.storePV(0, b)

	if got, want := pt.plies[0].pv, []board.Move{b, c}; !slices.Equal(got, want) {
		t.Errorf("PV at ply 0 = %v, want %v (d truncated)", got, want)
	}
}

func TestStackReuse(t *testing.T) {
	m := NewMinimaxEngine()
	m.prepareStack(MaxSearchPly)
	a, b := pvMove(2), pvMove(3)
	p := &m.plies[2]
	p.storeKiller(a)
	p.orderBuffer(3)[0] = 42
	p.staticEval = 10
	m.storePV(2, b)
	m.storePV(MaxSearchPly-1, a)
	m.plies[3].orderBuffer(3)[0] = 7
	if m.plies[3].isKillerMove(a) || p.scores[0] != 42 {
		t.Fatal("neighboring plies share move ordering state")
	}
	m.resetPV()
	if len(p.pv) != 0 || p.staticEval != 10 {
		t.Fatal("iteration reset must clear only the PV")
	}
	m.storePV(2, b)
	m.prepareStack(1)
	if !p.isKillerMove(a) || cap(p.scores) < 3 || p.staticEval != noStaticEval || len(p.pv) != 0 {
		t.Fatal("incorrect state after starting a new search")
	}
	m.storePV(1+PVArrayMargin, a)
	if cap(m.plies[1+PVArrayMargin].pv) != 0 {
		t.Fatal("old deep PV survives a shallower search")
	}
	m.ClearSearchState()
	if p.isKillerMove(a) || p.scores != nil || p.pv != nil {
		t.Fatal("new game retained stack state")
	}
}

func TestSearchResultOwnsPV(t *testing.T) {
	m := NewMinimaxEngine()
	search := func(fen string, depth int) Result {
		b := testutil.MustFromFEN(t, fen)
		return m.FindBestMove(t.Context(), b, movegen.SideToMove(b), Config{MaxDepth: depth})
	}
	first := search(middlegameFEN, 5)
	want := slices.Clone(first.Stats.PrincipalVariation)
	if len(want) == 0 || want[0] != first.BestMove {
		t.Fatal("expected a completed PV")
	}
	search(rfpStartFEN, 3)
	if !slices.Equal(first.Stats.PrincipalVariation, want) {
		t.Fatal("stack reuse overwrote a previous result")
	}
}

func TestKillerMoveIdentity(t *testing.T) {
	var p plyState
	a, b, c := pvMove(2), pvMove(3), pvMove(4)
	p.storeKiller(a)
	p.storeKiller(b)
	duplicate := a
	duplicate.Piece = board.WhiteKnight
	p.storeKiller(duplicate)
	promotion := a
	promotion.Promotion = board.WhiteQueen
	if !p.isKillerMove(duplicate) || p.isKillerMove(promotion) {
		t.Fatal("killers must match from, to and promotion only")
	}
	p.storeKiller(c)
	if p.isKillerMove(a) || !p.isKillerMove(b) || !p.isKillerMove(c) {
		t.Fatal("duplicate changed killer replacement order")
	}
}
