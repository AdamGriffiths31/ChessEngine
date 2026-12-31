package game

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/book"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

func testMove(fromFile, fromRank, toFile, toRank int) board.Move {
	return board.Move{
		From:      board.NewSquare(fromFile, fromRank),
		To:        board.NewSquare(toFile, toRank),
		Piece:     board.Empty,
		Promotion: board.Empty,
	}
}

func kingStep(fromRank, toRank int) board.Move {
	return testMove(4, fromRank, 4, toRank)
}

func TestEngineHashHistoryTracksRealMoves(t *testing.T) {
	engine := NewEngine()

	if got := len(engine.HashHistory()); got != 1 {
		t.Fatalf("HashHistory() length = %d after NewEngine, want 1 (just the starting position)", got)
	}
	startHash := engine.HashHistory()[0]

	if err := engine.MakeMove(testMove(4, 1, 4, 3)); err != nil {
		t.Fatalf("MakeMove failed: %v", err)
	}

	history := engine.HashHistory()
	if len(history) != 2 {
		t.Fatalf("HashHistory() length = %d after one move, want 2", len(history))
	}
	if history[0] != startHash {
		t.Errorf("HashHistory()[0] changed after a move: got %d, want the original start hash %d", history[0], startHash)
	}
	wantCurrent := book.GetPolyglotHash().HashPosition(engine.GetState().Board)
	if history[1] != wantCurrent {
		t.Errorf("HashHistory()[1] = %d, want %d (hash of the current position)", history[1], wantCurrent)
	}
}

func TestEngineReset(t *testing.T) {
	engine := NewEngine()

	if err := engine.MakeMove(testMove(4, 1, 4, 3)); err != nil {
		t.Fatalf("Failed to make move: %v", err)
	}

	engine.Reset()

	state := engine.GetState()
	currentPlayer := engine.GetCurrentPlayer()
	if currentPlayer != movegen.White {
		t.Errorf("Expected turn to be White after reset, got %v", currentPlayer)
	}

	if state.GameOver {
		t.Errorf("Expected game to not be over after reset")
	}

	piece := state.Board.GetPiece(1, 4)
	if piece != board.WhitePawn {
		t.Errorf("Expected white pawn at e2 after reset, got %c", piece)
	}
}

func TestEngineDetectsGameOver(t *testing.T) {
	shuffle := []board.Move{
		kingStep(2, 3), kingStep(5, 6), kingStep(3, 2), kingStep(6, 5),
		kingStep(2, 3), kingStep(5, 6), kingStep(3, 2), kingStep(6, 5),
	}
	tests := []struct {
		name       string
		fen        string
		moves      []board.Move
		wantDraw   bool
		wantWinner movegen.Player
	}{
		{"checkmate", "rnbqkbnr/pppp1ppp/8/4p3/6P1/5P2/PPPPP2P/RNBQKBNR b KQkq - 0 2", []board.Move{testMove(3, 7, 7, 3)}, false, movegen.Black},
		{"stalemate", "k7/8/8/1Q6/8/8/8/7K w - - 0 1", []board.Move{testMove(1, 4, 1, 5)}, true, 0},
		{"50-move rule", "8/8/4k3/8/8/4K3/8/8 w - - 99 50", []board.Move{kingStep(2, 3)}, true, 0},
		{"threefold repetition", "8/8/4k3/8/8/4K3/8/8 w - - 0 1", shuffle, true, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewEngine()
			if err := engine.LoadFromFEN(tt.fen); err != nil {
				t.Fatalf("failed to load FEN: %v", err)
			}
			for i, move := range tt.moves {
				if err := engine.MakeMove(move); err != nil {
					t.Fatalf("move %d failed: %v", i, err)
				}
			}

			state := engine.GetState()
			if !state.GameOver {
				t.Fatal("GameOver = false, want true")
			}
			if state.IsDraw != tt.wantDraw {
				t.Errorf("IsDraw = %v, want %v", state.IsDraw, tt.wantDraw)
			}
			if state.Winner != tt.wantWinner {
				t.Errorf("Winner = %v, want %v", state.Winner, tt.wantWinner)
			}
		})
	}
}
