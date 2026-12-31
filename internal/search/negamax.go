package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

// nodeInfo holds the position and window after the TT probe. Move search
// raises a local alpha so the original bound stays available for TT storage.
type nodeInfo struct {
	hash               uint64
	player             movegen.Player
	depth, ply         int
	alpha, beta        eval.EvaluationScore
	stmEval            eval.EvaluationScore
	lmpLimit           int
	collectPV, inCheck bool
	// excluded is the move a singular search leaves out. singular is the TT
	// move that search proved better than every alternative.
	excluded, singular board.Move
}

func sideRelative(score eval.EvaluationScore, player movegen.Player) eval.EvaluationScore {
	if player == movegen.Black {
		return -score
	}
	return score
}

func (m *searchState) pollCancel() bool {
	if m.stats.NodesSearched&1023 != 0 {
		return false
	}
	if maxNodes := m.config.MaxNodes; maxNodes > 0 && m.stats.NodesSearched >= maxNodes {
		m.cancelled = true
		return true
	}
	select {
	case <-m.done:
		m.cancelled = true
		return true
	default:
		return false
	}
}

func (m *searchState) negamax(player movegen.Player, depth int, alpha, beta eval.EvaluationScore, ply int, collectPV bool) eval.EvaluationScore {
	b := m.board

	m.stats.NodesSearched++
	if ply < len(m.stats.NodesByDepth) {
		m.stats.NodesByDepth[ply]++
	}

	if m.pollCancel() {
		return alpha
	}

	inCheck := movegen.IsKingInCheck(b, player)
	if inCheck {
		depth++
	}

	hash := b.GetHash()
	if m.isDrawNode(hash, inCheck) {
		return eval.DrawScore
	}

	alpha = max(alpha, -eval.MateScore+eval.EvaluationScore(ply))
	beta = min(beta, eval.MateScore-eval.EvaluationScore(ply+1))
	if alpha >= beta {
		return alpha
	}

	excluded := m.plies[ply].excluded
	candidate, isCandidate := m.findSingularCandidate(hash, depth, ply, inCheck, excluded)
	var ttMove board.Move
	if !excluded.IsValid() {
		var ttScore eval.EvaluationScore
		var ttDone bool
		ttMove, ttScore, alpha, beta, ttDone = m.probeTT(hash, depth, ply, alpha, beta)
		if ttDone {
			return ttScore
		}
	}

	if depth <= 0 {
		if m.enterQuiescenceNode() {
			return alpha
		}
		return m.quiescenceBody(player, alpha, beta, ply, hash, inCheck)
	}

	// Null move and singular searches below use this ply and the next one.
	if ply >= MaxSearchPly-1 {
		return m.quiescence(player, alpha, beta, ply)
	}

	n := nodeInfo{
		hash: hash, player: player, depth: depth, ply: ply,
		alpha: alpha, beta: beta, collectPV: collectPV, inCheck: inCheck,
		lmpLimit: 3 + depth*depth, excluded: excluded,
	}
	if !inCheck {
		n.stmEval = sideRelative(m.evaluator.Evaluate(b), player)
	}
	if m.updateImproving(&n) {
		n.lmpLimit *= 2
	}
	if !excluded.IsValid() {
		if score, done := m.tryReverseFutility(&n); done {
			return score
		}
		if score, done := m.tryNullMove(&n); done {
			return score
		}
		if score, done := m.tryRazoring(&n); done {
			return score
		}
	}
	if isCandidate {
		if score, done := m.trySingular(&n, candidate); done {
			return score
		}
	}

	return m.searchMoves(&n, ttMove)
}

// singularCandidate is a TT move whose stored score is deep enough to test
// whether every other move is clearly worse.
type singularCandidate struct {
	move  board.Move
	score eval.EvaluationScore
}

func (m *searchState) findSingularCandidate(hash uint64, depth, ply int, inCheck bool, excluded board.Move) (singularCandidate, bool) {
	if depth < SingularMinDepth || inCheck || excluded.IsValid() || m.transpositionTable == nil ||
		ply >= SingularMaxPlyFactor*m.rootDepth {
		return singularCandidate{}, false
	}
	entry, found := m.transpositionTable.Probe(hash)
	if !found || entry.GetDepth() < depth-SingularTTDepthMargin || entry.GetType() == EntryUpperBound {
		return singularCandidate{}, false
	}
	c := singularCandidate{move: entry.GetMove(), score: scoreFromTT(entry.Score, ply)}
	return c, c.move.IsValid() && !isMateScore(c.score)
}

// trySingular searches the position without the TT move against a bound just
// below its stored score. If nothing reaches the bound, the TT move is
// extended. If something does and the bound already beats beta, two moves
// fail high and the node is cut.
func (m *searchState) trySingular(n *nodeInfo, c singularCandidate) (score eval.EvaluationScore, done bool) {
	m.stats.SingularSearches++
	bound := c.score - eval.EvaluationScore(SingularMargin*n.depth)

	m.plies[n.ply].excluded = c.move
	score = m.negamax(n.player, (n.depth-1)/2, bound-1, bound, n.ply, false)
	m.plies[n.ply].excluded = board.Move{}

	switch {
	case m.cancelled:
		return n.alpha, true
	case score < bound:
		m.stats.SingularExtensions++
		n.singular = c.move
	case bound >= n.beta && n.beta-n.alpha == 1 && !isMateScore(n.beta):
		m.stats.SingularCutoffs++
		m.stats.CutNodes++
		return bound, true
	}
	return 0, false
}

func (m *searchState) isDrawNode(hash uint64, inCheck bool) bool {
	b := m.board
	if m.isDrawByRepetition(hash, b.GetHalfMoveClock()) || isInsufficientMaterial(b) {
		return true
	}
	return !inCheck && b.GetHalfMoveClock() >= FiftyMoveHalfMoves
}

func (m *searchState) searchMoves(n *nodeInfo, ttMove board.Move) eval.EvaluationScore {
	b := m.board
	qsearch := n.depth == 0
	capturesOnly := qsearch && !n.inCheck
	alpha, bestScore := n.alpha, -scoreInfinity
	var bestMove board.Move
	if capturesOnly {
		bestScore = n.stmEval
		alpha = max(alpha, bestScore)
	}
	picker := m.newMovePicker(n, ttMove)
	defer movegen.ReleaseMoveList(picker.list)
	// placed counts the moves searched or put off so far. It gives each move
	// its number for late move reductions.
	searched, placed, quiets := 0, 0, 0
	hasLegal := false
	searching := m.searchingAt(n.depth)
	var deferred []deferredMove
	for !m.cancelled {
		next, ok := m.nextMove(n, &picker, &deferred)
		if !ok {
			break
		}

		move := next.move
		givesCheck, counter := m.classifyMove(n, next, alpha, quiets)
		if counter != nil {
			// Quiescence needs one legal move. Full search needs one searched
			// move before it can skip legality checks on later quiets.
			if searched == 0 && (!qsearch || !hasLegal) {
				undo, ok := m.tryMove(move, n.player)
				if !ok {
					continue
				}
				b.UnmakeMove(undo)
				hasLegal = true
			}
			(*counter)++
			continue
		}
		if searching.shouldDefer(n.hash, next, searched) {
			// Count it now, so the moves after it are pruned and reduced as usual.
			placed++
			quiets += quietCount(move)
			deferred = append(deferred, deferredMove{move, placed, givesCheck})
			continue
		}
		undo, ok := m.tryMove(move, n.player)
		if !ok {
			continue
		}
		hasLegal = true

		if qsearch {
			if capturesOnly && move.IsCapture && m.seeCalculator.SEE(b, move) < QSEEPruneThreshold {
				b.UnmakeMove(undo)
				continue
			}
			score := -m.quiescence(n.player.Opponent(), -n.beta, -alpha, n.ply+1)
			b.UnmakeMove(undo)
			bestScore = max(bestScore, score)
			alpha = max(alpha, score)
			if alpha >= n.beta {
				break
			}
			continue
		}

		searched++
		if next.number == 0 {
			placed++
			quiets += quietCount(move)
			next.number = placed
		}
		m.addHistory(b.GetHash())
		if n.collectPV {
			m.plies[n.ply+1].clearPV()
		}
		searching.add(n.hash, move)
		score := m.searchChild(n, move, givesCheck, next.number, alpha)
		searching.remove(n.hash, move)
		b.UnmakeMove(undo)
		m.removeHistory()
		if score > bestScore {
			bestScore, bestMove = score, move
		}
		if score > alpha {
			alpha = score
			if n.collectPV {
				m.storePV(n.ply, move)
			}
			if alpha >= n.beta {
				m.recordCutoff(n, move, searched, bestScore, picker.earlierMoves())
				return n.beta
			}
		}
	}
	if !hasLegal {
		return m.handleNoLegalMoves(n)
	}
	return m.finishMoves(n, searched, bestScore, bestMove)
}

func quietCount(move board.Move) int {
	if move.IsQuiet() {
		return 1
	}
	return 0
}

func (m *searchState) finishMoves(n *nodeInfo, searched int, bestScore eval.EvaluationScore, bestMove board.Move) eval.EvaluationScore {
	if n.depth > 0 {
		if searched == 0 {
			return n.alpha
		}
		if bestScore > n.alpha {
			m.stats.PVNodes++
		} else {
			m.stats.AllNodes++
		}
	}
	if !n.excluded.IsValid() {
		m.storeTT(n.hash, n.depth, n.ply, n.alpha, n.beta, bestScore, bestMove)
	}
	return bestScore
}

// classifyMove shares the result of MoveGivesCheck between pruning and LMR.
// Delay updating the pruning counter until any required legality test passes.
func (m *searchState) classifyMove(n *nodeInfo, next deferredMove, alpha eval.EvaluationScore, quiets int) (givesCheck bool, counter *int64) {
	move := next.move
	switch {
	case next.number > 0:
		return next.givesCheck, nil
	case n.inCheck:
		return false, nil
	case n.depth == 0:
		if move.IsCapture && isDeltaPruned(move, n.stmEval, alpha) {
			return false, &m.stats.DeltaPruned
		}
	case move.IsQuiet():
		if board.MoveGivesCheck(m.board, move) {
			return true, nil
		}
		if m.plies[n.ply].isKillerMove(move) || isMateScore(alpha) {
			return false, nil
		}
		if n.depth <= FutilityMaxDepth && n.stmEval+FutilityMargins[n.depth] <= alpha {
			return false, &m.stats.FutilityPrunes
		}
		if n.beta-n.alpha <= 1 && n.depth <= LMPMaxDepth && quiets >= n.lmpLimit {
			return false, &m.stats.LMPPrunes
		}
	}
	return false, nil
}

func (m *searchState) searchChild(n *nodeInfo, move board.Move, givesCheck bool, legalMoveCount int, alpha eval.EvaluationScore) eval.EvaluationScore {
	opponent := n.player.Opponent()
	newDepth := n.depth - 1
	if n.singular.IsValid() && sameMove(&move, &n.singular) {
		newDepth++
	}

	if legalMoveCount == 1 {
		return -m.negamax(opponent, newDepth, -n.beta, -alpha, n.ply+1, n.collectPV)
	}

	// Root scouts collect the PV and always search at full depth.
	root := n.ply == 0
	reduction := 0
	if !root {
		reduction = m.calculateLMRReduction(n, legalMoveCount, givesCheck, move)
	}
	reducedDepth := newDepth - reduction
	if reduction > 0 {
		m.stats.LMRReductions++
	}

	score := -m.negamax(opponent, reducedDepth, -alpha-1, -alpha, n.ply+1, root)
	if score > alpha && reducedDepth < newDepth {
		m.stats.LMRReSearches++
		score = -m.negamax(opponent, newDepth, -alpha-1, -alpha, n.ply+1, false)
	}
	if score > alpha && score < n.beta {
		score = -m.negamax(opponent, newDepth, -n.beta, -alpha, n.ply+1, n.collectPV)
	}
	return score
}

func (m *searchState) lookupTT(hash uint64) (TranspositionEntry, bool) {
	if m.transpositionTable == nil {
		return TranspositionEntry{}, false
	}
	m.stats.TTProbes++
	entry, found := m.transpositionTable.Probe(hash)
	if found {
		m.stats.TTHits++
	}
	return entry, found
}

func (m *searchState) probeTT(hash uint64, depth, ply int, alpha, beta eval.EvaluationScore) (ttMove board.Move, score, alphaOut, betaOut eval.EvaluationScore, done bool) {
	entry, found := m.lookupTT(hash)
	if !found {
		return ttMove, 0, alpha, beta, false
	}
	ttMove = entry.GetMove()
	if entry.GetDepth() < depth {
		return ttMove, 0, alpha, beta, false
	}

	score, alpha, beta, done = entry.applyBounds(ply, alpha, beta)
	// Root children use tighter bounds but, above the horizon, must still be
	// searched for the PV.
	if !done || (ply == 1 && depth > 0) {
		return ttMove, 0, alpha, beta, false
	}
	m.stats.recordTTCutoff(entry.GetType())
	return ttMove, score, alpha, beta, true
}

func (m *searchState) tryReverseFutility(n *nodeInfo) (score eval.EvaluationScore, done bool) {
	if n.inCheck || n.depth <= 0 || n.depth > RFPMaxDepth ||
		n.beta-n.alpha != 1 ||
		isMateScore(n.beta) ||
		!hasNonPawnMaterial(m.board, n.player) {
		return 0, false
	}
	margin := eval.EvaluationScore(n.depth * RFPMargin)
	if n.stmEval-margin >= n.beta {
		m.stats.RFPCutoffs++
		m.stats.CutNodes++
		return n.stmEval - margin, true
	}
	return 0, false
}

func (m *searchState) tryNullMove(n *nodeInfo) (score eval.EvaluationScore, done bool) {
	b := m.board
	if n.inCheck || n.depth < NullMoveMinDepth || n.stmEval < n.beta || isMateScore(n.beta) {
		return 0, false
	}

	if !hasNonPawnMaterial(b, n.player) {
		m.stats.NullMoveZugzwangSkipped++
		return 0, false
	}

	if b.AllPieces.PopCount() <= NullMoveMaxPieces {
		m.stats.NullMoveSparseSkipped++
		return 0, false
	}

	nullReduction := NullMoveReduction + n.depth/NullMoveDepthDivisor

	m.stats.NullMoves++

	nullUndo := b.MakeNullMove()

	nullScore := -m.negamax(n.player.Opponent(), n.depth-1-nullReduction, -n.beta, -n.beta+1, n.ply+1, false)

	b.UnmakeNullMove(nullUndo)

	if nullScore >= n.beta && nullScore < eval.MateScore-MateDistanceThreshold {
		m.stats.NullCutoffs++
		m.stats.CutNodes++
		return n.beta, true
	}
	return 0, false
}

func isInsufficientMaterial(b *board.Board) bool {
	if b.AllPieces.PopCount() > 3 {
		return false
	}
	return b.GetPieceBitboard(board.WhitePawn)|b.GetPieceBitboard(board.BlackPawn)|
		b.GetPieceBitboard(board.WhiteRook)|b.GetPieceBitboard(board.BlackRook)|
		b.GetPieceBitboard(board.WhiteQueen)|b.GetPieceBitboard(board.BlackQueen) == 0
}

func hasNonPawnMaterial(b *board.Board, player movegen.Player) bool {
	if player == movegen.White {
		return b.WhitePieces&^(b.GetPieceBitboard(board.WhitePawn)|b.GetPieceBitboard(board.WhiteKing)) != 0
	}
	return b.BlackPieces&^(b.GetPieceBitboard(board.BlackPawn)|b.GetPieceBitboard(board.BlackKing)) != 0
}

func (m *searchState) tryRazoring(n *nodeInfo) (score eval.EvaluationScore, done bool) {
	if n.inCheck || n.depth != 1 || isMateScore(n.alpha) || n.stmEval+RazoringMargin >= n.alpha {
		return 0, false
	}

	m.stats.RazoringAttempts++

	qScore := m.quiescence(n.player, n.alpha, n.beta, n.ply)

	if qScore <= n.alpha {
		m.stats.RazoringCutoffs++
		m.stats.AllNodes++
		return qScore, true
	}
	m.stats.RazoringFailed++
	return 0, false
}

func (m *searchState) recordCutoff(n *nodeInfo, move board.Move, legalMoveCount int, bestScore eval.EvaluationScore, tried []board.Move) {
	m.stats.recordMoveCutoff(legalMoveCount)

	if !move.IsCapture {
		m.plies[n.ply].storeKiller(move)
		m.historyTable.Bonus(move, n.depth)
	}
	for j := range tried {
		earlier := &tried[j]
		if !earlier.IsQuiet() || sameMove(earlier, &move) {
			continue
		}
		m.historyTable.Malus(*earlier, n.depth)
	}

	if !n.excluded.IsValid() {
		m.storeTT(n.hash, n.depth, n.ply, n.alpha, n.beta, bestScore, move)
	}
}

func (m *searchState) handleNoLegalMoves(n *nodeInfo) eval.EvaluationScore {
	if n.excluded.IsValid() {
		return n.alpha
	}
	if n.depth == 0 && !n.inCheck {
		return n.stmEval
	}
	score := eval.DrawScore
	if n.inCheck {
		score = -eval.MateScore + eval.EvaluationScore(n.ply)
	}
	// A cancelled search may stop before it finds a legal move.
	if n.depth > 0 && !m.cancelled && m.transpositionTable != nil {
		m.transpositionTable.Store(n.hash, n.depth, scoreToTT(score, n.ply), EntryExact, board.Move{})
	}
	return score
}

func (m *searchState) calculateLMRReduction(n *nodeInfo, legalMoveCount int, givesCheck bool, move board.Move) int {
	if n.depth < LMRMinDepth ||
		legalMoveCount <= LMRMinMoves ||
		n.inCheck ||
		!move.IsQuiet() ||
		m.plies[n.ply].isKillerMove(move) {
		return 0
	}

	reduction := LMRTable[min(n.depth, lmrTableDepths-1)][min(legalMoveCount, lmrTableMoves-1)]

	historyScore := m.historyTable.GetHistoryScore(move)
	switch {
	case historyScore > HistoryHighThreshold:
		return 0
	case historyScore > HistoryMedThreshold:
		reduction = reduction * 2 / 3
	case historyScore < HistoryLowThreshold:
		reduction = reduction * 4 / 3
	}

	reduction = min(reduction, n.depth-1)

	if givesCheck {
		reduction = min(reduction, 1)
	}

	return reduction
}
