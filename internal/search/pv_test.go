package search

import (
	"slices"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func pvMove(file int) board.Move {
	return board.Move{
		From: board.Square{File: 0, Rank: 1},
		To:   board.NewSquare(file, 3),
	}
}

func TestPVTable_StoresAndPropagatesLine(t *testing.T) {
	pt := newPVTable(10)
	a, b, c := pvMove(4), pvMove(5), pvMove(6)

	pt.store(2, c)
	pt.store(1, b)
	pt.store(0, a)

	for ply, want := range [][]board.Move{{a, b, c}, {b, c}, {c}} {
		if got := pt.lineAt(ply); !slices.Equal(got, want) {
			t.Errorf("lineAt(%d) = %v, want %v", ply, got, want)
		}
	}
}

func TestPVTable_TruncatesAtRowCapacity(t *testing.T) {
	pt := newPVTable(2)
	c, d := pvMove(6), pvMove(7)
	pt.lines[1][0], pt.lines[1][1] = c, d

	b := pvMove(5)
	pt.store(0, b)

	if got, want := pt.lineAt(0), []board.Move{b, c}; !slices.Equal(got, want) {
		t.Errorf("lineAt(0) = %v, want %v (d truncated)", got, want)
	}
}
