package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func TestContinuationHistoryKeysOnPreviousMove(t *testing.T) {
	t.Parallel()
	c := NewContinuationHistory()
	prev := board.Move{Piece: board.BlackPawn, To: sq(4, 4)}
	other := board.Move{Piece: board.BlackKnight, To: sq(4, 4)}
	reply := board.Move{Piece: board.WhiteKnight, From: sq(6, 0), To: sq(5, 2)}

	c.Update(continuationKey(prev), reply, 100)

	if got := c.Get(continuationKey(prev), reply); got != 100 {
		t.Fatalf("score after bonus = %d, want 100", got)
	}
	if got := c.Get(continuationKey(other), reply); got != 0 {
		t.Fatalf("score after a different previous move = %d, want 0", got)
	}
	if got := c.Get(noContinuation, reply); got != 0 {
		t.Fatalf("score after a null move = %d, want 0", got)
	}
}

func TestContinuationHistoryStaysBounded(t *testing.T) {
	t.Parallel()
	c := NewContinuationHistory()
	prev := continuationKey(board.Move{Piece: board.WhiteQueen, To: sq(2, 1)})
	reply := board.Move{Piece: board.BlackKing, To: sq(4, 7)}

	for range 1000 {
		c.Update(prev, reply, HistoryMaxScore)
	}
	if got := c.Get(prev, reply); got > HistoryMaxScore {
		t.Fatalf("score %d exceeds %d", got, HistoryMaxScore)
	}
	for range 1000 {
		c.Update(prev, reply, -HistoryMaxScore)
	}
	if got := c.Get(prev, reply); got < -HistoryMaxScore {
		t.Fatalf("score %d below %d", got, -HistoryMaxScore)
	}

	c.Age()
	if got := c.Get(prev, reply); got != -HistoryMaxScore/HistoryDecayFactor {
		t.Fatalf("score after Age = %d, want %d", got, -HistoryMaxScore/HistoryDecayFactor)
	}
}

func TestRecordCutoff_UpdatesContinuationOfSearchedQuiets(t *testing.T) {
	t.Parallel()
	m := newStateWithTT()
	prev := board.Move{Piece: board.BlackPawn, From: sq(4, 6), To: sq(4, 4)}
	m.plies[0].moveKey = noContinuation
	m.plies[1].moveKey = int16(continuationKey(prev))
	best := board.Move{Piece: board.WhiteKnight, From: sq(6, 0), To: sq(5, 2)}
	tried := board.Move{Piece: board.WhitePawn, From: sq(0, 1), To: sq(0, 2)}

	m.recordCutoff(&nodeInfo{depth: 4, ply: 2, hash: stageTTHash}, best, 2, 50, []board.Move{tried})

	if got := m.contHistory.Get(continuationKey(prev), best); got != 16 {
		t.Errorf("cutoff reply scored %d, want 16", got)
	}
	if got := m.contHistory.Get(continuationKey(prev), tried); got != -16 {
		t.Errorf("failed reply scored %d, want -16", got)
	}
}

func TestButterflyHistoryStaysBounded(t *testing.T) {
	t.Parallel()
	h := NewHistoryTable()
	move := board.Move{Piece: board.WhiteKnight, From: sq(6, 0), To: sq(5, 2)}

	for range 1000 {
		h.Malus(move, 128)
	}
	if got := h.GetHistoryScore(move); got < -HistoryMaxScore {
		t.Fatalf("score %d below %d", got, -HistoryMaxScore)
	}
}
