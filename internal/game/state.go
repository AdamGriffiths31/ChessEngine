// Package game provides the chess game engine with game state management.
package game

import (
	"fmt"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/book"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

// State holds the current state of a chess game.
type State struct {
	Board    *board.Board
	GameOver bool
	Winner   movegen.Player
	IsDraw   bool
}

// Engine manages the chess game state and move execution.
type Engine struct {
	state       *State
	hashHistory []uint64
}

// NewEngine creates a new chess engine with starting position.
func NewEngine() *Engine {
	e := &Engine{}
	e.Reset()
	return e
}

// HashHistory returns the real-game position-hash sequence tracked
// internally for threefold detection: oldest first, ending with the hash of
// the current position. Reset to just the new starting position by Reset
// and LoadFromFEN, appended to by MakeMove.
func (e *Engine) HashHistory() []uint64 {
	return e.hashHistory
}

// GetCurrentPlayer returns the current player based on board's side to move
func (e *Engine) GetCurrentPlayer() movegen.Player {
	return movegen.SideToMove(e.state.Board)
}

// GetState returns the current game state.
func (e *Engine) GetState() *State {
	return e.state
}

// MakeMove applies a move to the game board.
func (e *Engine) MakeMove(move board.Move) error {
	err := e.state.Board.MakeMove(move)
	if err != nil {
		return fmt.Errorf("failed to make move %s%s: %w", move.From.String(), move.To.String(), err)
	}

	hash := book.GetPolyglotHash().HashPosition(e.state.Board)
	e.hashHistory = append(e.hashHistory, hash)
	e.checkGameOver(hash)
	return nil
}

func (e *Engine) checkGameOver(hash uint64) {
	currentPlayer := e.GetCurrentPlayer()
	legalMoves := movegen.GenerateAllMoves(e.state.Board, currentPlayer)
	legalCount := legalMoves.Count
	movegen.ReleaseMoveList(legalMoves)

	switch {
	case legalCount == 0:
		e.state.GameOver = true
		if movegen.IsKingInCheck(e.state.Board, currentPlayer) {
			e.state.Winner = currentPlayer.Opponent()
		} else {
			e.state.IsDraw = true
		}
	case e.state.Board.GetHalfMoveClock() >= 100:
		e.state.GameOver = true
		e.state.IsDraw = true
	case e.occursThreeTimes(hash):
		e.state.GameOver = true
		e.state.IsDraw = true
	}
}

func (e *Engine) occursThreeTimes(hash uint64) bool {
	count := 0
	for _, h := range e.hashHistory {
		if h == hash {
			count++
		}
	}
	return count >= 3
}

// Reset returns the engine to the starting position.
func (e *Engine) Reset() {
	if err := e.LoadFromFEN(board.StartFEN); err != nil {
		panic(fmt.Sprintf("failed to create starting position: %v", err))
	}
}

// LoadFromFEN loads a position from FEN notation.
func (e *Engine) LoadFromFEN(fen string) error {
	newBoard, err := board.FromFEN(fen)
	if err != nil {
		return fmt.Errorf("failed to parse FEN %q: %w", fen, err)
	}

	e.state = &State{
		Board: newBoard,
	}
	hash := book.GetPolyglotHash().HashPosition(newBoard)
	e.hashHistory = []uint64{hash}
	e.checkGameOver(hash)
	return nil
}
