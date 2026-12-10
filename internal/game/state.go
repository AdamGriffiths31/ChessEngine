// Package game provides the chess game engine with game state management.
package game

import (
	"fmt"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/book"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

// Player represents which side is to move in the game.
type Player = movegen.Player

// Player constants representing the two sides in chess.
const (
	White = movegen.White
	Black = movegen.Black
)

// State holds the current state of a chess game.
type State struct {
	Board     *board.Board
	MoveCount int
	GameOver  bool
	Winner    Player
	IsDraw    bool
}

// Engine manages the chess game state and move execution.
type Engine struct {
	state       *State
	generator   *movegen.Generator
	hashHistory []uint64
}

func startingPosition() (*State, uint64) {
	initialBoard, err := board.FromFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		panic(fmt.Sprintf("failed to create starting position: %v", err))
	}

	return &State{
		Board:     initialBoard,
		MoveCount: 1,
		GameOver:  false,
	}, book.GetPolyglotHash().HashPosition(initialBoard)
}

// NewEngine creates a new chess engine with starting position.
func NewEngine() *Engine {
	state, hash := startingPosition()
	return &Engine{
		state:       state,
		generator:   movegen.NewGenerator(),
		hashHistory: []uint64{hash},
	}
}

// HashHistory returns the real-game position-hash sequence tracked
// internally for threefold detection: oldest first, ending with the hash of
// the current position. Reset to just the new starting position by Reset
// and LoadFromFEN, appended to by MakeMove.
func (e *Engine) HashHistory() []uint64 {
	return e.hashHistory
}

// GetCurrentPlayer returns the current player based on board's side to move
func (e *Engine) GetCurrentPlayer() Player {
	if e.state.Board.GetSideToMove() == "w" {
		return White
	}
	return Black
}

// GetState returns the current game state.
func (e *Engine) GetState() *State {
	return e.state
}

// MakeMove applies a move to the game board.
func (e *Engine) MakeMove(move board.Move) error {
	if move.Piece == board.Empty || move.Piece == 0 {
		move.Piece = e.state.Board.PieceAt(move.From)
	}

	err := e.state.Board.MakeMove(move)
	if err != nil {
		return fmt.Errorf("failed to make move %s%s: %w", move.From.String(), move.To.String(), err)
	}

	e.state.MoveCount = e.state.Board.GetFullMoveNumber()
	e.updateGameOverState()
	return nil
}

func (e *Engine) updateGameOverState() {
	hash := book.GetPolyglotHash().HashPosition(e.state.Board)
	e.hashHistory = append(e.hashHistory, hash)
	e.checkGameOver(hash)
}

func (e *Engine) checkGameOver(hash uint64) {
	currentPlayer := e.GetCurrentPlayer()
	legalMoves := e.generator.GenerateAllMoves(e.state.Board, currentPlayer)
	legalCount := legalMoves.Count
	movegen.ReleaseMoveList(legalMoves)

	switch {
	case legalCount == 0:
		e.state.GameOver = true
		if e.generator.IsKingInCheck(e.state.Board, currentPlayer) {
			e.state.Winner = opponentOf(currentPlayer)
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

func opponentOf(p Player) Player {
	if p == White {
		return Black
	}
	return White
}

// Reset returns the engine to the starting position.
func (e *Engine) Reset() {
	state, hash := startingPosition()
	e.state = state
	e.hashHistory = []uint64{hash}
}

// GetCurrentFEN returns the current position in FEN notation.
func (e *Engine) GetCurrentFEN() string {
	return e.state.Board.ToFEN()
}

// LoadFromFEN loads a position from FEN notation.
func (e *Engine) LoadFromFEN(fen string) error {
	newBoard, err := board.FromFEN(fen)
	if err != nil {
		return fmt.Errorf("failed to parse FEN %q: %w", fen, err)
	}

	e.state = &State{
		Board:     newBoard,
		MoveCount: newBoard.GetFullMoveNumber(),
	}
	hash := book.GetPolyglotHash().HashPosition(newBoard)
	e.hashHistory = []uint64{hash}
	e.checkGameOver(hash)
	return nil
}
