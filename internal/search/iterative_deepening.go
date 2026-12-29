// Package search provides chess move search algorithms and transposition table implementation.
package search

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

type rootCandidate struct {
	RootMove
	exact bool
}

type rootSearch struct {
	player  movegen.Player
	moves   []rootCandidate
	partial RootMove
	start   time.Time
}

// Keep the initial move ordering, including its tie breaks. Only the first
// legal move is needed as a fallback if the search stops before depth one.
func (m *searchState) rootCandidates(player movegen.Player) []rootCandidate {
	b := m.board
	var ttMove board.Move
	if entry, found := m.lookupTT(b.GetHash()); found {
		ttMove = entry.GetMove()
	}
	picker := m.fullMovePicker(player, 0, ttMove)
	defer movegen.ReleaseMoveList(picker.list)
	candidates := make([]rootCandidate, 0, picker.list.Count)
	for {
		move, ok := picker.next(m)
		if !ok {
			break
		}
		if len(candidates) == 0 {
			undo, ok := m.tryMove(move, player)
			if !ok {
				continue
			}
			b.UnmakeMove(undo)
		}
		candidates = append(candidates, rootCandidate{RootMove: RootMove{Move: move}})
	}
	return candidates
}

func (m *searchState) runIterativeDeepening(ctx context.Context, player movegen.Player, startTime time.Time) Result {
	b, config := m.board, &m.config
	rs := rootSearch{player: player, start: startTime, moves: m.rootCandidates(player)}
	if len(rs.moves) == 0 {
		score := eval.DrawScore
		if movegen.IsKingInCheck(b, player) {
			score = -eval.MateScore
		}
		return Result{Score: score, Stats: Stats{StopReason: StopReasonNoLegalMoves}}
	}

	best := rs.moves[0].RootMove
	stats := &m.stats
	m.prepareStack(config.MaxDepth)
	for depth := 1 + m.depthOffset; depth <= config.MaxDepth; depth++ {
		if ctx.Err() != nil || rs.expired(config.MaxTime) || (config.MaxNodes > 0 && stats.NodesSearched >= config.MaxNodes) {
			break
		}

		m.rootDepth = depth
		it := m.searchWithAspiration(&rs, depth, best.Score)
		if m.cancelled || rs.expired(config.MaxTime) {
			if rs.partial.Score > best.Score {
				best = rs.partial
				stats.PrincipalVariation = []board.Move{best.Move}
			}
			break
		}

		best = RootMove{Move: it.BestMove, Score: it.Score}
		it.Nodes, it.Elapsed = stats.NodesSearched, time.Since(startTime)
		stats.Depth = depth
		stats.Iterations = append(stats.Iterations, it)
		stats.RootMoves = rs.rankMoves(MaxLoggedRootMoves)
		// Save the completed line before the next iteration reuses the stack.
		stats.PrincipalVariation = append(stats.PrincipalVariation[:0], m.plies[0].pv...)

		switch {
		case best.Score >= eval.MateScore-1 || best.Score <= -eval.MateScore+1:
			stats.StopReason = StopReasonMate
		case shouldStopOnSoftTime(config.SoftTime, softElapsed(*config, startTime), stats.Iterations):
			stats.StopReason = StopReasonTime
		case config.SoftNodes > 0 && stats.NodesSearched >= config.SoftNodes:
			stats.StopReason = StopReasonNodes
		default:
			continue
		}
		break
	}

	if stats.StopReason == "" {
		switch {
		case stats.Depth >= config.MaxDepth:
			stats.StopReason = StopReasonDepth
		case errors.Is(ctx.Err(), context.Canceled):
			stats.StopReason = StopReasonCancelled
		case config.MaxNodes > 0 && stats.NodesSearched >= config.MaxNodes:
			stats.StopReason = StopReasonNodes
		default:
			stats.StopReason = StopReasonTime
		}
	}
	stats.Time = time.Since(startTime)
	return Result{BestMove: best.Move, Score: best.Score, Stats: *stats}
}

func (rs *rootSearch) expired(limit time.Duration) bool {
	return limit > 0 && time.Since(rs.start) >= limit
}

func (m *searchState) searchWithAspiration(rs *rootSearch, depth int, prevScore eval.EvaluationScore) Iteration {
	it := Iteration{Depth: depth}
	rs.partial = RootMove{Score: -scoreInfinity}
	for window := eval.EvaluationScore(AspirationWindow); depth > 1 && window <= 1000; window *= 2 {
		alpha, beta := prevScore-window, prevScore+window
		it.Score, it.BestMove = m.searchRootMoves(rs, depth, alpha, beta)
		switch {
		case it.Score <= alpha:
			it.AspirationFailLows++
		case it.Score >= beta:
			it.AspirationFailHighs++
		default:
			return it
		}
	}
	it.Score, it.BestMove = m.searchRootMoves(rs, depth, -scoreInfinity, scoreInfinity)
	return it
}

func (m *searchState) searchRootMoves(rs *rootSearch, depth int, alpha, beta eval.EvaluationScore) (eval.EvaluationScore, board.Move) {

	n := nodeInfo{player: rs.player, depth: depth, alpha: alpha, beta: beta, collectPV: true}
	best := RootMove{Score: -scoreInfinity}
	searched := 0
	searching, rootHash := m.searchingAt(depth), m.board.GetHash()
	order := make([]int, len(rs.moves), 2*len(rs.moves))
	for i := range order {
		order[i] = i
	}
	for pos := 0; pos < len(order); pos++ {
		if m.cancelled || (searched > 0 && rs.expired(m.config.MaxTime)) {
			break
		}
		candidate := &rs.moves[order[pos]]
		move := candidate.Move
		candidate.Score, candidate.exact = -scoreInfinity, false
		if pos < len(rs.moves) && searching.shouldDefer(rootHash, deferredMove{move: move}, searched) {
			order = append(order, order[pos])
			continue
		}
		undo, ok := m.tryMove(move, rs.player)
		if !ok {
			continue
		}

		searched++
		m.addHistory(m.board.GetHash())
		m.plies[1].clearPV()
		searching.add(rootHash, move)
		score := m.searchChild(&n, move, false, searched, alpha)
		searching.remove(rootHash, move)
		m.board.UnmakeMove(undo)
		m.removeHistory()

		candidate.Score = score
		// A scout inside the window always gets a full-window re-search.
		candidate.exact = score > alpha && score < beta
		if !m.cancelled && score > alpha && score > rs.partial.Score {
			rs.partial = candidate.RootMove
		}
		if score > best.Score {
			best = candidate.RootMove
			alpha = max(alpha, score)
			m.storePV(0, move)
		}
	}
	return best.Score, best.Move
}

// rankMoves preserves the previous search order for tied scores.
func (rs *rootSearch) rankMoves(limit int) []RootMove {
	slices.SortStableFunc(rs.moves, func(a, b rootCandidate) int { return cmp.Compare(b.Score, a.Score) })
	out := make([]RootMove, 0, limit)
	for _, candidate := range rs.moves {
		if len(out) == limit {
			break
		}
		if candidate.exact {
			out = append(out, candidate.RootMove)
		}
	}
	return out
}
