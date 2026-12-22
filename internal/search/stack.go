package search

import (
	"slices"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
)

// Each ply owns its ordering scratch and killers across searches. Evaluations
// belong to the current path and PV lengths to the current iteration.
type plyState struct {
	scores     []int
	killers    [2]killerMove
	staticEval eval.EvaluationScore
	// moveKey is the continuation key of the move being searched at this ply.
	moveKey int16
	// quiets holds the quiet moves searched so far at this ply.
	quiets []board.Move
	pv     []board.Move
}

// searchStack owns all per-ply storage for one engine.
type searchStack struct {
	plies   [MaxSearchPly]plyState
	pvMoves []board.Move
}

func (s *searchStack) prepareStack(maxDepth int) {
	// Each child line has room for one fewer move than its parent.
	limit := min(max(maxDepth, 0), len(s.plies)-PVArrayMargin) + PVArrayMargin
	size := limit * (limit + 1) / 2
	s.pvMoves = slices.Grow(s.pvMoves[:0], size)[:size]
	moves := s.pvMoves
	for i := range s.plies {
		p := &s.plies[i]
		p.staticEval = noStaticEval
		width := max(limit-i, 0)
		p.pv = moves[:0:width]
		moves = moves[width:]
	}
}

func (s *searchStack) resetPV() {
	for i := range cap(s.plies[0].pv) {
		s.plies[i].clearPV()
	}
}

func (p *plyState) clearPV() { p.pv = p.pv[:0] }

func (s *searchStack) storePV(ply int, move board.Move) {
	p := &s.plies[ply]
	if cap(p.pv) == 0 {
		return
	}
	line := p.pv[:cap(p.pv)]
	line[0] = move
	n := 1
	if ply+1 < len(s.plies) {
		n += copy(line[1:], s.plies[ply+1].pv)
	}
	p.pv = line[:n]
}

func (s *searchStack) updateImproving(n *nodeInfo) bool {
	if n.ply >= MaxSearchPly {
		return false
	}
	if n.inCheck {
		s.plies[n.ply].staticEval = noStaticEval
		return false
	}
	s.plies[n.ply].staticEval = n.stmEval
	// The root has no static evaluation to compare against.
	if n.ply <= 2 {
		return false
	}
	prev := s.plies[n.ply-2].staticEval
	return prev != noStaticEval && n.stmEval > prev
}
