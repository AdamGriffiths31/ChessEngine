package search

import "github.com/AdamGriffiths31/ChessEngine/internal/board"

// Killers need only the three fields used by sameMove.
type killerMove struct {
	from, to  board.Square
	promotion board.Piece
}

func (p *plyState) isKillerMove(move board.Move) bool {
	key := killerMove{move.From, move.To, move.Promotion}
	return key == p.killers[0] || key == p.killers[1]
}

func (p *plyState) storeKiller(move board.Move) {
	if !p.isKillerMove(move) {
		p.killers[1], p.killers[0] = p.killers[0], killerMove{move.From, move.To, move.Promotion}
	}
}
