package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestMovePicker_HistoryBeatsMereAttack(t *testing.T) {
	b := testutil.MustFromFEN(t, "7k/8/8/8/4r3/8/8/KN6 w - - 0 1")
	m := NewMinimaxEngine()

	moves := movegen.GenerateAllMoves(b, movegen.White)
	defer movegen.ReleaseMoveList(moves)

	find := func(to board.Square) board.Move {
		for i := range moves.Count {
			mv := moves.Moves[i]
			if mv.Piece == board.WhiteKnight && mv.To == to {
				return mv
			}
		}
		t.Fatalf("no knight move to %v", to)
		return board.Move{}
	}
	attacking := find(board.Square{File: 2, Rank: 2})
	learned := find(board.Square{File: 0, Rank: 2})

	for range 8 {
		m.historyTable.Bonus(learned, 6)
	}

	state := searchState{MinimaxEngine: m, board: b}
	picker := state.newMovePicker(&nodeInfo{player: movegen.White, depth: 1, ply: 1}, board.Move{})
	defer movegen.ReleaseMoveList(picker.list)
	// A child search can update the shared table before this picker resumes.
	m.historyTable.Bonus(attacking, 32)
	for {
		move, ok := picker.next(&state)
		if !ok {
			t.Fatal("missing knight moves")
		}
		if move == learned {
			return
		}
		if move == attacking {
			t.Fatal("learned-history quiet move must come first")
		}
	}
}

func TestMovePickerTablePromotion(t *testing.T) {
	b := testutil.MustFromFEN(t, "k6r/6P1/8/8/8/8/8/4K3 w - - 0 1")
	m := searchState{MinimaxEngine: NewMinimaxEngine(), board: b}
	tt := board.Move{From: sq(6, 6), To: sq(7, 7), Promotion: board.WhiteKnight}
	p := m.fullMovePicker(movegen.White, 1, tt)
	defer movegen.ReleaseMoveList(p.list)
	first, ok := p.next(&m)
	if !ok || !sameMove(&first, &tt) || !first.IsCapture || first.Captured != board.BlackRook {
		t.Fatalf("expected generated capture underpromotion, got %+v", first)
	}
	for i, mv := range p.list.Moves[:p.list.Count] {
		if mv.IsCapture && p.scores[i] != promotionScore(mv.Promotion) {
			t.Fatal("capture evaluation ran before the table move was searched")
		}
	}
	second, ok := p.next(&m)
	if !ok || second.UCI() != "g7h8q" {
		t.Fatalf("expected capture promotion next, got %+v", second)
	}
	seen := map[board.Move]bool{first: true, second: true}
	for {
		mv, ok := p.next(&m)
		if !ok {
			break
		}
		if seen[mv] {
			t.Fatalf("duplicate move %s", mv.UCI())
		}
		seen[mv] = true
	}
	if len(seen) != p.list.Count {
		t.Errorf("picked %d of %d moves", len(seen), p.list.Count)
	}
}

func TestMovePickerCheckEvasions(t *testing.T) {
	b := testutil.MustFromFEN(t, "1k2r3/8/8/8/8/8/R7/4K3 w - - 0 1")
	m := searchState{MinimaxEngine: NewMinimaxEngine(), board: b}
	n := nodeInfo{player: movegen.White, ply: 1, inCheck: true}
	tt := board.Move{From: sq(0, 1), To: sq(0, 2), Promotion: board.Empty}
	p := m.newMovePicker(&n, tt)
	defer movegen.ReleaseMoveList(p.list)
	block := false
	for {
		mv, ok := p.next(&m)
		if !ok {
			break
		}
		if mv.Piece == board.WhiteRook {
			if mv.UCI() != "a2e2" {
				t.Fatalf("non-evasion: %s", mv.UCI())
			}
			block = true
		}
	}
	if !block {
		t.Fatal("missed quiet block in quiescence")
	}
}
