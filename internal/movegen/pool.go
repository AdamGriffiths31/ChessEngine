package movegen

import (
	"sync"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

const preAllocCapacity = 128

var moveListPool = sync.Pool{
	New: func() any {
		return &MoveList{Moves: make([]board.Move, 0, preAllocCapacity)}
	},
}

// GetMoveList retrieves a clean MoveList from the pool for reuse.
// Always returns a list with Count=0 and empty Moves slice.
// Must be paired with ReleaseMoveList() when done to return it to the pool.
func GetMoveList() *MoveList {
	return moveListPool.Get().(*MoveList)
}

// ReleaseMoveList returns a MoveList to the pool for reuse.
func ReleaseMoveList(ml *MoveList) {
	ml.Clear()
	moveListPool.Put(ml)
}
