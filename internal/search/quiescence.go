package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

func (m *searchState) enterQuiescenceNode() bool {
	m.stats.NodesSearched++
	m.stats.QNodes++

	return m.pollCancel()
}

func (m *searchState) quiescence(player movegen.Player, alpha, beta eval.EvaluationScore, ply int) eval.EvaluationScore {
	b := m.board

	if m.enterQuiescenceNode() {
		return alpha
	}

	hash := b.GetHash()
	if entry, found := m.lookupTT(hash); found {
		var score eval.EvaluationScore
		var done bool
		score, alpha, beta, done = entry.applyBounds(ply, alpha, beta)
		if done {
			return score
		}
	}

	return m.quiescenceBody(player, alpha, beta, ply, hash, movegen.IsKingInCheck(b, player))
}

func (m *searchState) quiescenceBody(player movegen.Player, alpha, beta eval.EvaluationScore, ply int, hash uint64, inCheck bool) eval.EvaluationScore {
	b := m.board
	if ply >= MaxSearchPly-1 {
		return sideRelative(m.evaluator.Evaluate(b), player)
	}

	n := nodeInfo{player: player, ply: ply, alpha: alpha, beta: beta, hash: hash, inCheck: inCheck}
	if !inCheck {
		n.stmEval = sideRelative(m.evaluator.Evaluate(b), player)
		if n.stmEval >= beta {
			return beta
		}
	}
	return m.searchMoves(&n, board.Move{})
}

func isDeltaPruned(move board.Move, standPat, alpha eval.EvaluationScore) bool {
	gain := deltaCaptureValue(move.Captured)
	if move.HasPromotion() {
		gain += QDeltaPromoBonus
	}
	return standPat+gain+QDeltaMargin < alpha
}

// deltaCaptureValue is the NNUE eval gained by winning victim, measured from
// the start position with that piece removed.
func deltaCaptureValue(victim board.Piece) eval.EvaluationScore {
	switch victim {
	case board.WhitePawn, board.BlackPawn:
		return 110
	case board.WhiteKnight, board.BlackKnight, board.WhiteBishop, board.BlackBishop:
		return 490
	case board.WhiteRook, board.BlackRook:
		return 700
	case board.WhiteQueen, board.BlackQueen:
		return 1210
	}
	return 0
}

func oppositePlayer(player movegen.Player) movegen.Player {
	if player == movegen.White {
		return movegen.Black
	}
	return movegen.White
}
