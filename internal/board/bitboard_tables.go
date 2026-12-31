package board

// Precomputed attack tables for chess pieces
var (
	KnightAttacks [64]Bitboard
	KingAttacks   [64]Bitboard

	WhitePawnAttacks [64]Bitboard
	BlackPawnAttacks [64]Bitboard

	BetweenTable [64][64]Bitboard
)

func init() {
	kingSteps := [][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}}

	initializeStepAttacks(&KnightAttacks, [][2]int{
		{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2},
		{1, -2}, {1, 2}, {2, -1}, {2, 1},
	})
	initializeStepAttacks(&KingAttacks, kingSteps)
	initializeStepAttacks(&WhitePawnAttacks, [][2]int{{-1, 1}, {1, 1}})
	initializeStepAttacks(&BlackPawnAttacks, [][2]int{{-1, -1}, {1, -1}})
	initializeBetweenTable(kingSteps)
}

// initializeStepAttacks fills table with the squares one {file, rank} step away.
func initializeStepAttacks(table *[64]Bitboard, steps [][2]int) {
	for square := range table {
		file, rank := SquareToFileRank(square)
		for _, step := range steps {
			if f, r := file+step[0], rank+step[1]; onBoard(f, r) {
				table[square] = table[square].SetBit(FileRankToSquare(f, r))
			}
		}
	}
}

func initializeBetweenTable(directions [][2]int) {
	for from := range BetweenTable {
		file, rank := SquareToFileRank(from)
		for _, d := range directions {
			var between Bitboard
			for f, r := file+d[0], rank+d[1]; onBoard(f, r); f, r = f+d[0], r+d[1] {
				to := FileRankToSquare(f, r)
				BetweenTable[from][to] = between
				between = between.SetBit(to)
			}
		}
	}
}

// GetKnightAttacks returns the knight attack pattern for a given square
func GetKnightAttacks(square int) Bitboard {
	return KnightAttacks[square]
}

// GetKingAttacks returns the king attack pattern for a given square
func GetKingAttacks(square int) Bitboard {
	return KingAttacks[square]
}

// GetPawnAttacks returns the pawn attack pattern for a given square and color
func GetPawnAttacks(square int, color BitboardColor) Bitboard {
	if color == BitboardWhite {
		return WhitePawnAttacks[square]
	}
	return BlackPawnAttacks[square]
}

// GetBetween returns the squares between two squares (exclusive)
func GetBetween(sq1, sq2 int) Bitboard {
	return BetweenTable[sq1][sq2]
}
