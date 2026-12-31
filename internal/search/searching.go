package search

import (
	"sync/atomic"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

const (
	// deferMinDepth is the shallowest depth at which a thread puts off a move
	// that another thread is searching. Below it the check costs more than it saves.
	deferMinDepth = 3

	searchingSets = 1 << 14
	searchingWays = 4
)

// searchingTable lists the moves that threads are searching right now, so
// another thread can search something else first and then find the result in
// the transposition table. A nil table lists nothing. It is only a hint: when
// threads race or a set is full, a move may be missed and searched twice, which
// is harmless.
type searchingTable struct {
	sets [searchingSets][searchingWays]uint64
}

// searchingAt returns the shared list for a node of the given depth, or nil
// when moves there should not be put off.
func (m *searchState) searchingAt(depth int) *searchingTable {
	if depth < deferMinDepth {
		return nil
	}
	return m.searching
}

// deferredMove is a move put off until the end of the move list. number is
// its place in the original order, which sets its late move reduction. It has
// already passed the pruning tests, so it is not tested again.
type deferredMove struct {
	move       board.Move
	number     int
	givesCheck bool
}

// nextMove returns the picker's next move with number 0, then the deferred
// ones. It skips the move a singular search leaves out.
func (m *searchState) nextMove(n *nodeInfo, picker *movePicker, deferred *[]deferredMove) (next deferredMove, ok bool) {
	for {
		move, ok := picker.next(m)
		if !ok {
			break
		}
		if !n.excluded.IsValid() || !sameMove(&move, &n.excluded) {
			return deferredMove{move: move}, true
		}
	}
	if len(*deferred) == 0 {
		return deferredMove{}, false
	}
	next = (*deferred)[0]
	*deferred = (*deferred)[1:]
	return next, true
}

// searchingKey identifies move in the position with the given hash.
func searchingKey(hash uint64, move board.Move) uint64 {
	id := uint64(move.From.Index()) | uint64(move.To.Index())<<6 | uint64(move.Promotion)<<12
	return hash ^ (id+1)*0x9E3779B97F4A7C15
}

func (t *searchingTable) has(hash uint64, move board.Move) bool {
	if t == nil {
		return false
	}
	key := searchingKey(hash, move)
	set := &t.sets[key%searchingSets]
	for i := range set {
		if atomic.LoadUint64(&set[i]) == key {
			return true
		}
	}
	return false
}

// shouldDefer reports whether another thread is searching move. The first
// move of a node is never put off, because the others need its score, and no
// move is put off twice.
func (t *searchingTable) shouldDefer(hash uint64, next deferredMove, searched int) bool {
	return searched > 0 && next.number == 0 && t.has(hash, next.move)
}

func (t *searchingTable) add(hash uint64, move board.Move) {
	if t == nil {
		return
	}
	key := searchingKey(hash, move)
	set := &t.sets[key%searchingSets]
	for i := range set {
		switch atomic.LoadUint64(&set[i]) {
		case key:
			return
		case 0:
			atomic.StoreUint64(&set[i], key)
			return
		}
	}
	atomic.StoreUint64(&set[0], key)
}

func (t *searchingTable) remove(hash uint64, move board.Move) {
	if t == nil {
		return
	}
	key := searchingKey(hash, move)
	set := &t.sets[key%searchingSets]
	for i := range set {
		if atomic.LoadUint64(&set[i]) == key {
			atomic.StoreUint64(&set[i], 0)
		}
	}
}
