package eval

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func TestPassedPawnBonusGrowsTowardPromotion(t *testing.T) {
	t.Parallel()
	for rank := 1; rank < 6; rank++ {
		if PassedPawnBonus[rank] >= PassedPawnBonus[rank+1] {
			t.Errorf("PassedPawnBonus[%d] = %d, not less than rank %d (%d)",
				rank, PassedPawnBonus[rank], rank+1, PassedPawnBonus[rank+1])
		}
	}
}

func TestPawnStructureRules(t *testing.T) {
	t.Parallel()
	score := func(white ...int) int {
		return evaluatePawnsSimple(bitboardOf(white...), 0)
	}
	const (
		a3, b3, c3, d3, f3 = 16, 17, 18, 19, 21
		b2, c2, d2         = 9, 10, 11
		c4, d4             = 26, 27
		e3, e6             = 20, 44
		d5, f7             = 35, 53
	)

	if got, want := score(e6), score(e3); got <= want {
		t.Errorf("passed pawn on e6 scored %d, not above the same pawn on e3 (%d)", got, want)
	}
	if got, want := score(b3, c3), score(b3, d3); got <= want {
		t.Errorf("connected pawns scored %d, not above unconnected ones (%d)", got, want)
	}
	if got, want := score(c2, c3, c4), score(b3, d3, f3); got >= want {
		t.Errorf("tripled pawns scored %d, not below the same count spread out (%d)", got, want)
	}

	if !isIsolatedPawn(bitboardOf(a3), 0) {
		t.Error("a-file pawn with no neighbor should be isolated")
	}
	if isIsolatedPawn(bitboardOf(a3, b2), 0) {
		t.Error("a-file pawn beside the b-file should not be isolated")
	}
	if isConnectedPawn(bitboardOf(e3, d4), e3, true) {
		t.Error("a friendly pawn ahead should not connect a white pawn")
	}
	if !isConnectedPawn(bitboardOf(e3, d2), e3, true) {
		t.Error("a friendly pawn on the backward diagonal should connect a white pawn")
	}
	if !isConnectedPawn(bitboardOf(e6, f7), e6, false) {
		t.Error("a black pawn should be connected by support from the rank above")
	}
	if isConnectedPawn(bitboardOf(e6, d5), e6, false) {
		t.Error("a friendly pawn ahead should not connect a black pawn")
	}
}

func bitboardOf(squares ...int) board.Bitboard {
	var bb board.Bitboard
	for _, sq := range squares {
		bb = bb.SetBit(sq)
	}
	return bb
}
