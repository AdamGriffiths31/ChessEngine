package search

import (
	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
)

const (
	correctionBits = 14
	correctionSize = 1 << correctionBits

	// correctionLimit bounds a table entry. One update moves an entry by at
	// most a quarter of it.
	correctionLimit     = 1024
	correctionMaxUpdate = correctionLimit / 4

	// correctionScale turns the weighted entry sum into centipawns, so the
	// correction never exceeds 4*correctionLimit/correctionScale = 64.
	correctionScale = 64
)

// correctionTable holds the running difference between search scores and
// static evals, from the side to move's point of view.
type correctionTable [2][correctionSize]int16

// correctionHistory learns how far the static eval is off for positions that
// share a pawn structure or one side's piece placement.
type correctionHistory struct {
	pawns  correctionTable
	pieces [2]correctionTable
}

// correctionKeys are the table slots of one position.
type correctionKeys struct {
	side   int
	pawns  uint32
	pieces [2]uint32
}

func (h *correctionHistory) clear() { *h = correctionHistory{} }

func newCorrectionKeys(b *board.Board, player movegen.Player) correctionKeys {
	k := correctionKeys{
		pawns: correctionSlot(mixBitboards(
			b.GetPieceBitboard(board.WhitePawn), b.GetPieceBitboard(board.BlackPawn))),
		pieces: [2]uint32{
			correctionSlot(mixBitboards(
				b.GetPieceBitboard(board.WhiteKnight), b.GetPieceBitboard(board.WhiteBishop),
				b.GetPieceBitboard(board.WhiteRook), b.GetPieceBitboard(board.WhiteQueen),
				b.GetPieceBitboard(board.WhiteKing))),
			correctionSlot(mixBitboards(
				b.GetPieceBitboard(board.BlackKnight), b.GetPieceBitboard(board.BlackBishop),
				b.GetPieceBitboard(board.BlackRook), b.GetPieceBitboard(board.BlackQueen),
				b.GetPieceBitboard(board.BlackKing))),
		},
	}
	if player == movegen.Black {
		k.side = 1
	}
	return k
}

func mixBitboards(bitboards ...board.Bitboard) uint64 {
	var h uint64
	for _, bb := range bitboards {
		h = (h ^ uint64(bb)) * 0x9E3779B97F4A7C15
		h ^= h >> 32
	}
	return h
}

func correctionSlot(h uint64) uint32 {
	return uint32((h * 0x9E3779B97F4A7C15) >> (64 - correctionBits))
}

// correct returns the static eval adjusted by what earlier searches found.
func (h *correctionHistory) correct(k *correctionKeys, score eval.EvaluationScore) eval.EvaluationScore {
	sum := 2*int(h.pawns[k.side][k.pawns]) +
		int(h.pieces[0][k.side][k.pieces[0]]) +
		int(h.pieces[1][k.side][k.pieces[1]])
	const limit = int(eval.MateScore) - MateDistanceThreshold - 1
	return eval.EvaluationScore(min(max(int(score)+sum/correctionScale, -limit), limit))
}

func (h *correctionHistory) update(k *correctionKeys, depth, diff int) {
	bonus := min(max(diff*depth/8, -correctionMaxUpdate), correctionMaxUpdate)
	addCorrection(&h.pawns[k.side][k.pawns], bonus)
	addCorrection(&h.pieces[0][k.side][k.pieces[0]], bonus)
	addCorrection(&h.pieces[1][k.side][k.pieces[1]], bonus)
}

func addCorrection(entry *int16, bonus int) {
	v := int(*entry)
	*entry = int16(v + bonus - v*max(bonus, -bonus)/correctionLimit)
}

// setStaticEval fills in the node's corrected static eval.
func (m *searchState) setStaticEval(n *nodeInfo) {
	n.corrKeys = newCorrectionKeys(m.board, n.player)
	n.stmEval = m.corrections.correct(&n.corrKeys, sideRelative(m.evaluator.Evaluate(m.board), n.player))
}

// learnCorrection records the gap between the search score and the static
// eval. It skips nodes where the gap says nothing about the eval: checks,
// tactical best moves, mates, and bounds the static eval already satisfies.
func (m *searchState) learnCorrection(n *nodeInfo, bestScore eval.EvaluationScore, bestMove board.Move) {
	if m.cancelled || n.inCheck || n.depth == 0 || n.excluded.IsValid() || isMateScore(bestScore) ||
		bestMove.IsCapture || bestMove.HasPromotion() {
		return
	}
	if (bestScore <= n.alpha && bestScore >= n.stmEval) || (bestScore >= n.beta && bestScore <= n.stmEval) {
		return
	}
	m.corrections.update(&n.corrKeys, n.depth, int(bestScore)-int(n.stmEval))
}
