package board

import (
	"testing"
)

func TestSlidingPieceAttacksConsistency(t *testing.T) {
	t.Parallel()

	testSquares := []int{A1, E4, H8, D5}

	for _, square := range testSquares {
		occupancies := []Bitboard{
			0,
			Bitboard(0x0F0F0F0F0F0F0F0F),
			Bitboard(0x8142241818244281),
			Bitboard(0xFFFFFFFFFFFFFFFF),
		}

		for _, occupancy := range occupancies {
			magicRookAttacks := GetRookAttacks(square, occupancy)
			calculatedRookAttacks := rookRays(square, occupancy)

			if magicRookAttacks != calculatedRookAttacks {
				t.Errorf("Rook magic attacks don't match calculated attacks for square %s",
					SquareToString(square))
			}

			magicBishopAttacks := GetBishopAttacks(square, occupancy)
			calculatedBishopAttacks := bishopRays(square, occupancy)

			if magicBishopAttacks != calculatedBishopAttacks {
				t.Errorf("Bishop magic attacks don't match calculated attacks for square %s",
					SquareToString(square))
			}
		}
	}
}

func TestRelevantOccupancyMasks(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		square      int
		rookBits    int
		bishopBits  int
		description string
	}{
		{A1, 12, 6, "corner square"},
		{E4, 10, 9, "center square"},
		{H8, 12, 6, "corner square"},
		{A4, 11, 5, "edge square"},
		{E1, 11, 5, "edge square"},
	}

	for _, tc := range testCases {
		rookMask := relevantOccupancy(tc.square, &rookDirections)
		bishopMask := relevantOccupancy(tc.square, &bishopDirections)

		if rookMask.PopCount() != tc.rookBits {
			t.Errorf("Rook relevant occupancy for %s (%s) should have %d bits, got %d",
				SquareToString(tc.square), tc.description, tc.rookBits, rookMask.PopCount())
		}

		if bishopMask.PopCount() != tc.bishopBits {
			t.Errorf("Bishop relevant occupancy for %s (%s) should have %d bits, got %d",
				SquareToString(tc.square), tc.description, tc.bishopBits, bishopMask.PopCount())
		}

		if rookMask.HasBit(tc.square) {
			t.Errorf("Rook relevant occupancy should not include the piece's own square")
		}

		if bishopMask.HasBit(tc.square) {
			t.Errorf("Bishop relevant occupancy should not include the piece's own square")
		}
	}
}

func BenchmarkRookAttacks(b *testing.B) {
	occupancy := Bitboard(0x123456789ABCDEF0)
	b.ResetTimer()
	for range b.N {
		_ = GetRookAttacks(E4, occupancy)
	}
}

func BenchmarkBishopAttacks(b *testing.B) {
	occupancy := Bitboard(0x123456789ABCDEF0)
	b.ResetTimer()
	for range b.N {
		_ = GetBishopAttacks(E4, occupancy)
	}
}

func BenchmarkCalculateRookAttacks(b *testing.B) {
	occupancy := Bitboard(0x123456789ABCDEF0)
	b.ResetTimer()
	for range b.N {
		_ = rookRays(E4, occupancy)
	}
}

func BenchmarkCalculateBishopAttacks(b *testing.B) {
	occupancy := Bitboard(0x123456789ABCDEF0)
	b.ResetTimer()
	for range b.N {
		_ = bishopRays(E4, occupancy)
	}
}

func rookRays(square int, occupancy Bitboard) Bitboard {
	return rayAttacks(square, occupancy, &rookDirections)
}

func bishopRays(square int, occupancy Bitboard) Bitboard {
	return rayAttacks(square, occupancy, &bishopDirections)
}
