package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func TestContinuationHistoryKeysOnPreviousMove(t *testing.T) {
	t.Parallel()
	c := NewContinuationHistory()
	prev := board.Move{Piece: board.BlackPawn, To: board.NewSquare(36%8, 36/8)}
	other := board.Move{Piece: board.BlackKnight, To: board.NewSquare(36%8, 36/8)}
	reply := board.Move{Piece: board.WhiteKnight, From: board.NewSquare(6%8, 6/8), To: board.NewSquare(21%8, 21/8)}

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
	prev := continuationKey(board.Move{Piece: board.WhiteQueen, To: board.NewSquare(10%8, 10/8)})
	reply := board.Move{Piece: board.BlackKing, To: board.NewSquare(60%8, 60/8)}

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

func TestButterflyHistoryStaysBounded(t *testing.T) {
	t.Parallel()
	h := NewHistoryTable()
	move := board.Move{Piece: board.WhiteKnight, From: board.NewSquare(6, 0), To: board.NewSquare(5, 2)}

	for range 1000 {
		h.Malus(move, 128)
	}
	if got := h.GetHistoryScore(move); got < -HistoryMaxScore {
		t.Fatalf("score %d below %d", got, -HistoryMaxScore)
	}
}
