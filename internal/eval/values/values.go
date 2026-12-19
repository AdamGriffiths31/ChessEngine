// Package values provides piece values and position evaluation tables for chess evaluation.
package values

// GetPieceValue returns the value of a piece, given as its FEN letter, in
// centipawns. Black pieces score negative.
func GetPieceValue(piece byte) int {
	switch piece {
	case 'P':
		return 100
	case 'N':
		return 320
	case 'B':
		return 330
	case 'R':
		return 500
	case 'Q':
		return 900
	case 'p':
		return -100
	case 'n':
		return -320
	case 'b':
		return -330
	case 'r':
		return -500
	case 'q':
		return -900
	default:
		return 0
	}
}

// GetPositionalBonus returns the middlegame PST bonus for a piece at a given position
func GetPositionalBonus(piece byte, rank, file int) int {
	return positionalBonus(piece, rank, file, false)
}

// GetPositionalBonusEndgame returns the endgame PST bonus for a piece at a given position.
// For pieces whose tables do not differ by phase this matches the middlegame value.
func GetPositionalBonusEndgame(piece byte, rank, file int) int {
	return positionalBonus(piece, rank, file, true)
}

func positionalBonus(piece byte, rank, file int, endgame bool) int {
	square := rank*8 + file
	flipped := square ^ 56

	switch piece {
	case 'N':
		return KnightTable[square]
	case 'n':
		return -KnightTable[flipped]
	case 'B':
		return BishopTable[square]
	case 'b':
		return -BishopTable[flipped]
	case 'R':
		return RookTable[square]
	case 'r':
		return -RookTable[flipped]
	case 'Q':
		return QueenTable[square]
	case 'q':
		return -QueenTable[flipped]
	case 'P':
		if endgame {
			return PawnTableEndgame[square]
		}
		return PawnTable[square]
	case 'p':
		if endgame {
			return -PawnTableEndgame[flipped]
		}
		return -PawnTable[flipped]
	case 'K':
		if endgame {
			return KingTableEndgame[square]
		}
		return KingTable[square]
	case 'k':
		if endgame {
			return -KingTableEndgame[flipped]
		}
		return -KingTable[flipped]
	default:
		return 0
	}
}

// KnightTable is oriented a1-first: index 0 = a1, index 63 = h8 (White's perspective).
var KnightTable = [64]int{
	-50, -40, -30, -30, -30, -30, -40, -50,
	-40, -20, 0, 5, 5, 0, -20, -40,
	-30, 5, 10, 15, 15, 10, 5, -30,
	-30, 0, 15, 20, 20, 15, 0, -30,
	-30, 5, 15, 20, 20, 15, 5, -30,
	-30, 0, 10, 15, 15, 10, 0, -30,
	-40, -20, 0, 0, 0, 0, -20, -40,
	-50, -40, -30, -30, -30, -30, -40, -50,
}

// BishopTable is the bishop piece-square table.
var BishopTable = [64]int{
	-20, -10, -10, -10, -10, -10, -10, -20,
	-10, 5, 0, 0, 0, 0, 5, -10,
	-10, 10, 10, 10, 10, 10, 10, -10,
	-10, 0, 10, 10, 10, 10, 0, -10,
	-10, 5, 5, 10, 10, 5, 5, -10,
	-10, 0, 5, 10, 10, 5, 0, -10,
	-10, 0, 0, 0, 0, 0, 0, -10,
	-20, -10, -10, -10, -10, -10, -10, -20,
}

// RookTable is the rook piece-square table.
var RookTable = [64]int{
	0, 0, 0, 5, 5, 0, 0, 0,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	5, 10, 10, 10, 10, 10, 10, 5,
	0, 0, 0, 0, 0, 0, 0, 0,
}

// QueenTable is the queen piece-square table.
var QueenTable = [64]int{
	-20, -10, -10, -5, -5, -10, -10, -20,
	-10, 0, 5, 0, 0, 0, 0, -10,
	-10, 5, 5, 5, 5, 5, 0, -10,
	0, 0, 5, 5, 5, 5, 0, -5,
	-5, 0, 5, 5, 5, 5, 0, -5,
	-10, 0, 5, 5, 5, 5, 0, -10,
	-10, 0, 0, 0, 0, 0, 0, -10,
	-20, -10, -10, -5, -5, -10, -10, -20,
}

// KingTable is the middlegame king piece-square table.
var KingTable = [64]int{
	20, 30, 10, 0, 0, 10, 30, 20,
	20, 20, 0, 0, 0, 0, 20, 20,
	-10, -20, -20, -20, -20, -20, -20, -10,
	-20, -30, -30, -40, -40, -30, -30, -20,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
}

// PawnTable is the middlegame pawn piece-square table.
var PawnTable = [64]int{
	0, 0, 0, 0, 0, 0, 0, 0,
	5, 10, 10, -20, -20, 10, 10, 5,
	5, -5, -10, 0, 0, -10, -5, 5,
	0, 0, 0, 20, 20, 0, 0, 0,
	5, 5, 10, 25, 25, 10, 5, 5,
	10, 10, 20, 30, 30, 20, 10, 10,
	50, 50, 50, 50, 50, 50, 50, 50,
	0, 0, 0, 0, 0, 0, 0, 0,
}

// PawnTableEndgame is the endgame pawn piece-square table.
var PawnTableEndgame = [64]int{
	0, 0, 0, 0, 0, 0, 0, 0,
	10, 10, 10, 10, 10, 10, 10, 10,
	10, 10, 10, 10, 10, 10, 10, 10,
	20, 20, 20, 20, 20, 20, 20, 20,
	30, 30, 30, 30, 30, 30, 30, 30,
	50, 50, 50, 50, 50, 50, 50, 50,
	80, 80, 80, 80, 80, 80, 80, 80,
	0, 0, 0, 0, 0, 0, 0, 0,
}

// KingTableEndgame is the endgame king piece-square table.
var KingTableEndgame = [64]int{
	-50, -40, -30, -20, -20, -30, -40, -50,
	-30, -20, -10, 0, 0, -10, -20, -30,
	-20, -10, 20, 30, 30, 20, -10, -20,
	-10, 0, 30, 40, 40, 30, 0, -10,
	-10, 0, 30, 40, 40, 30, 0, -10,
	-20, -10, 20, 30, 30, 20, -10, -20,
	-30, -20, -10, 0, 0, -10, -20, -30,
	-50, -40, -30, -20, -20, -30, -40, -50,
}
