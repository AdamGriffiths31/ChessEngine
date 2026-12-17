package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// pieceSquares is the number of (piece, to-square) pairs: 12 pieces x 64 squares.
const pieceSquares = 12 * 64

// noContinuation marks a ply whose move cannot key continuation history:
// a null move, or a ply before the root.
const noContinuation = -1

// contPieceIndex maps a board.Piece byte to 0..11, or -1 for anything else.
var contPieceIndex = func() [256]int8 {
	var idx [256]int8
	for i := range idx {
		idx[i] = -1
	}
	for i, p := range []board.Piece{
		board.WhitePawn, board.WhiteKnight, board.WhiteBishop, board.WhiteRook, board.WhiteQueen, board.WhiteKing,
		board.BlackPawn, board.BlackKnight, board.BlackBishop, board.BlackRook, board.BlackQueen, board.BlackKing,
	} {
		idx[p] = int8(i)
	}
	return idx
}()

// continuationKey returns the (moved piece, destination) key for move,
// or noContinuation when the piece is unknown.
func continuationKey(move board.Move) int {
	p := contPieceIndex[move.Piece]
	if p < 0 {
		return noContinuation
	}
	return int(p)*64 + move.To.Index()
}

// ContinuationHistory scores a quiet move by how often it caused a cutoff
// right after a given earlier move. Each earlier move is keyed by the piece it
// moved and the square it landed on, and so is the reply. The search reads
// two of these: one keyed on the opponent's last move (the reply to it) and
// one keyed on our own move before that (the follow-up to it).
// Entries stay within ±HistoryMaxScore, so int16 holds them and halves the
// table's cache footprint.
type ContinuationHistory struct {
	table [pieceSquares][pieceSquares]int16
}

// NewContinuationHistory creates an empty continuation history table.
func NewContinuationHistory() *ContinuationHistory {
	return &ContinuationHistory{}
}

// Get returns the score for reply after the move keyed by prev.
func (c *ContinuationHistory) Get(prev int, reply board.Move) int32 {
	if prev == noContinuation {
		return 0
	}
	key := continuationKey(reply)
	if key == noContinuation {
		return 0
	}
	return int32(c.table[prev][key])
}

// Update adds bonus (negative for a malus) to reply after the move keyed by prev,
// with the same gravity formula as the butterfly table.
func (c *ContinuationHistory) Update(prev int, reply board.Move, bonus int32) {
	if prev == noContinuation {
		return
	}
	key := continuationKey(reply)
	if key == noContinuation {
		return
	}
	entry := &c.table[prev][key]
	v := int32(*entry)
	v += bonus - (v*abs32(bonus))/HistoryMaxScore
	*entry = int16(v)
}

// Clear resets every entry to zero.
func (c *ContinuationHistory) Clear() {
	c.table = [pieceSquares][pieceSquares]int16{}
}

// Age halves every entry, like HistoryTable.Age.
func (c *ContinuationHistory) Age() {
	for i := range c.table {
		row := &c.table[i]
		for j := range row {
			row[j] /= HistoryDecayFactor
		}
	}
}

func abs32(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}

// setPlyMove records the move played at ply so deeper plies can key
// continuation history on it.
func (m *MinimaxEngine) setPlyMove(ply int, move board.Move) {
	if ply < MaxKillerDepth {
		m.searchState.moveKeys[ply] = int16(continuationKey(move))
	}
}

// setPlyNullMove records that ply played a null move.
func (m *MinimaxEngine) setPlyNullMove(ply int) {
	if ply < MaxKillerDepth {
		m.searchState.moveKeys[ply] = noContinuation
	}
}

// prevMoveKey returns the key of the move played back plies before ply.
func (m *MinimaxEngine) prevMoveKey(ply, back int) int {
	p := ply - back
	if p < 0 || p >= MaxKillerDepth {
		return noContinuation
	}
	return int(m.searchState.moveKeys[p])
}

// quietHistory sums butterfly history with the 1-ply and 2-ply continuation
// history for a quiet move chosen at ply.
func (m *MinimaxEngine) quietHistory(move board.Move, ply int) int32 {
	return m.historyTable.GetHistoryScore(move) +
		m.contHistory.Get(m.prevMoveKey(ply, 1), move) +
		m.contHistory.Get(m.prevMoveKey(ply, 2), move)
}

// updateContinuation applies bonus to move for both continuation keys at ply.
func (m *MinimaxEngine) updateContinuation(move board.Move, ply int, bonus int32) {
	bonus = max(-HistoryMaxScore, min(HistoryMaxScore, bonus))
	m.contHistory.Update(m.prevMoveKey(ply, 1), move, bonus)
	m.contHistory.Update(m.prevMoveKey(ply, 2), move, bonus)
}
