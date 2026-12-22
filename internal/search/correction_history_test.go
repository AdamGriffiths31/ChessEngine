package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

func correctionKeysFor(t *testing.T, fen string) correctionKeys {
	t.Helper()
	b, err := board.FromFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return newCorrectionKeys(b, movegen.SideToMove(b))
}

func TestCorrectionMovesTowardSearchScore(t *testing.T) {
	const fen = "4k3/pp3ppp/2n5/3p4/3P4/2N5/PP3PPP/4K3 w - - 0 1"
	k := correctionKeysFor(t, fen)
	for _, diff := range []int{200, -200} {
		var h correctionHistory
		for range 1000 {
			h.update(&k, 20, diff)
		}
		got := int(h.correct(&k, 0))
		if got*diff <= 0 || max(got, -got) > 4*correctionLimit/correctionScale {
			t.Errorf("diff %d: correction = %d, want the same sign and at most 64", diff, got)
		}
	}
}

func TestCorrectionIsPerSideToMove(t *testing.T) {
	white := correctionKeysFor(t, "4k3/pp3ppp/2n5/3p4/3P4/2N5/PP3PPP/4K3 w - - 0 1")
	black := correctionKeysFor(t, "4k3/pp3ppp/2n5/3p4/3P4/2N5/PP3PPP/4K3 b - - 0 1")
	var h correctionHistory
	h.update(&white, 20, 200)
	if got := h.correct(&black, 10); got != 10 {
		t.Errorf("black to move eval = %d, want the uncorrected 10", got)
	}
}

func TestLearnCorrectionSkipsUninformativeNodes(t *testing.T) {
	quiet := board.Move{Piece: board.WhiteKnight}
	capture := board.Move{Piece: board.WhiteKnight, IsCapture: true, Captured: board.BlackPawn}
	base := nodeInfo{depth: 8, alpha: 0, beta: 1, stmEval: 50}
	inCheck := base
	inCheck.inCheck = true

	tests := []struct {
		name  string
		node  nodeInfo
		score eval.EvaluationScore
		move  board.Move
		learn bool
	}{
		{"fail high above eval", base, 200, quiet, true},
		{"fail low below eval", base, -200, quiet, true},
		{"fail high below eval", base, 20, quiet, false},
		{"capture", base, 200, capture, false},
		{"in check", inCheck, 200, quiet, false},
		{"mate", base, eval.MateScore - 5, quiet, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := searchState{MinimaxEngine: &MinimaxEngine{}}
			m.learnCorrection(&tt.node, tt.score, tt.move)
			if learned := m.corrections != (correctionHistory{}); learned != tt.learn {
				t.Errorf("learned = %v, want %v", learned, tt.learn)
			}
		})
	}
}
