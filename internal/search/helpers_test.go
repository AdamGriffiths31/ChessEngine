package search

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

func sq(file, rank int) board.Square {
	return board.NewSquare(file, rank)
}

func assertLegalMove(t *testing.T, b *board.Board, player movegen.Player, move board.Move) {
	t.Helper()
	if !move.IsValid() {
		t.Fatalf("move %+v is not valid", move)
	}
	moves := movegen.GenerateAllMoves(b, player)
	defer movegen.ReleaseMoveList(moves)
	for i := range moves.Count {
		if moves.Moves[i] == move {
			return
		}
	}
	t.Errorf("move %s is not legal in this position", move.UCI())
}
