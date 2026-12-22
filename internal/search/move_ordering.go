package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

const (
	scoreGoodCapture   = 1000000
	scoreEqualCapture  = 900000
	scoreKiller        = 500000
	scoreBadCapture    = 50000
	scoreWorstCapture  = 25000
	scoreQueenPromo    = 9000
	scoreRookPromo     = 5000
	scoreMinorPromo    = 3000
	historyScoreScale  = 16
	badCaptureSEEFloor = 100
	worstCaptureOffset = 1000
)

func (p *plyState) orderBuffer(n int) []int {
	if cap(p.scores) < n {
		p.scores = make([]int, n)
	}
	p.scores = p.scores[:n]
	return p.scores
}

func getAbsPieceValue(piece board.Piece) int {
	value := eval.GetPieceValue(piece)
	if value < 0 {
		return -value
	}
	return value
}

type movePicker struct {
	list     *movegen.MoveList
	scores   []int
	evasions board.Bitboard
	index    int
	ttFirst  bool
}

// Search captures and promotions in quiescence, but all evasions in check.
func (m *searchState) newMovePicker(n *nodeInfo, ttMove board.Move) movePicker {
	if n.depth == 0 && !n.inCheck {
		list := movegen.GenerateCaptures(m.board, n.player)
		frame := &m.plies[n.ply]
		frame.scoreCaptures(list)
		return movePicker{list: list, scores: frame.scores, evasions: allSquares}
	}
	p := m.fullMovePicker(n.player, n.ply, ttMove)
	if n.inCheck {
		p.evasions = movegen.CheckEvasionMask(m.board, n.player)
	}
	return p
}

func (m *searchState) fullMovePicker(player movegen.Player, ply int, ttMove board.Move) movePicker {
	list := movegen.GeneratePseudoLegalMoves(m.board, player)
	frame := &m.plies[ply]
	p := movePicker{list: list, scores: frame.orderBuffer(list.Count), evasions: allSquares}
	// The TT stores only move identity. Use the generated move for its complete
	// flags, and the same swap as normal selection to preserve tie order.
	moves := list.Moves[:list.Count]
	if ttMove.IsValid() {
		for i := range moves {
			if sameMove(&moves[i], &ttMove) {
				moves[0], moves[i] = moves[i], moves[0]
				p.ttFirst = true
				break
			}
		}
	}
	// Descendants can update history. Freeze quiet scores before searching
	// the TT move, but defer capture evaluation until another move is needed.
	for i, move := range moves {
		score := 0
		if move.IsCapture && !p.ttFirst {
			score = m.getCaptureScore(m.board, move)
		}
		if move.HasPromotion() {
			score += promotionScore(move.Promotion)
		}
		if !move.IsCapture && frame.isKillerMove(move) {
			score = scoreKiller
		}
		if move.IsQuiet() {
			score += int(m.historyTable.GetHistoryScore(move)) * historyScoreScale
		}
		p.scores[i] = score
	}
	return p
}

func promotionScore(piece board.Piece) int {
	switch piece {
	case board.WhiteQueen, board.BlackQueen:
		return scoreQueenPromo
	case board.WhiteRook, board.BlackRook:
		return scoreRookPromo
	case board.WhiteBishop, board.BlackBishop, board.WhiteKnight, board.BlackKnight:
		return scoreMinorPromo
	}
	return 0
}

func (p *movePicker) pick(m *searchState, i int) {
	if p.ttFirst {
		if i == 0 {
			return
		}
		for j := i; j < p.list.Count; j++ {
			move := p.list.Moves[j]
			if move.IsCapture {
				p.scores[j] += m.getCaptureScore(m.board, move)
			}
		}
		p.ttFirst = false
	}

	best, score := i, p.scores[i]
	for j := i + 1; j < len(p.scores); j++ {
		if p.scores[j] > score {
			best, score = j, p.scores[j]
		}
	}
	if i != best {
		moves := p.list.Moves
		moves[i], moves[best] = moves[best], moves[i]
		p.scores[i], p.scores[best] = p.scores[best], p.scores[i]
	}
}

// next requires the parent position to be restored before every call.
func (p *movePicker) next(m *searchState) (board.Move, bool) {
	for p.index < p.list.Count {
		i := p.index
		p.index++
		if i+1 < p.list.Count {
			p.pick(m, i)
		}
		move := p.list.Moves[i]
		if !cannotEvade(&move, p.evasions) {
			return move, true
		}
	}
	return board.Move{}, false
}

func cannotEvade(move *board.Move, evasions board.Bitboard) bool {
	if evasions == allSquares || move.IsEnPassant || move.Piece == board.WhiteKing || move.Piece == board.BlackKing {
		return false
	}
	return !evasions.HasBit(move.To.Index())
}

// Include skipped pseudo-legal moves, as required by the history malus.
func (p *movePicker) earlierMoves() []board.Move {
	return p.list.Moves[:p.index-1]
}

func (p *plyState) scoreCaptures(moveList *movegen.MoveList) {
	buffer := p.orderBuffer(moveList.Count)

	for i := range moveList.Count {
		move := &moveList.Moves[i]
		buffer[i] = mvvLva(getAbsPieceValue(move.Captured), getAbsPieceValue(move.Piece))
	}
}

func mvvLva(victimValue, attackerValue int) int {
	return (victimValue * 10) - attackerValue
}

func (m *MinimaxEngine) getCaptureScore(b *board.Board, move board.Move) int {
	if move.Captured == board.Empty {
		return 0
	}

	victimValue := getAbsPieceValue(move.Captured)
	attackerValue := getAbsPieceValue(move.Piece)

	mvvLvaScore := mvvLva(victimValue, attackerValue)

	if victimValue > attackerValue {
		return scoreGoodCapture + mvvLvaScore
	}

	seeValue := m.seeCalculator.SEE(b, move)

	switch {
	case seeValue > 0:
		return scoreGoodCapture + seeValue + mvvLvaScore
	case seeValue == 0:
		return scoreEqualCapture + mvvLvaScore
	case seeValue >= -100:
		return scoreBadCapture + seeValue + badCaptureSEEFloor + mvvLvaScore
	}
	return scoreWorstCapture + seeValue + worstCaptureOffset + mvvLvaScore
}
