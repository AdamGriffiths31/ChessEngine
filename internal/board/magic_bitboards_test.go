package board

import "testing"

func TestSlidingAttacksMatchRaysForEveryOccupancy(t *testing.T) {
	t.Parallel()
	check := func(name string, dirs *[4][2]int, lookup func(int, Bitboard) Bitboard) {
		for square := range 64 {
			rays := rayAttacks(square, 0, dirs)
			for occupancy, more := Bitboard(0), true; more; more = occupancy != 0 {
				if got, want := lookup(square, occupancy), rayAttacks(square, occupancy, dirs); got != want {
					t.Fatalf("%s on %s, occupancy %#x: got %#x, want %#x", name, SquareToString(square), occupancy, got, want)
				}
				occupancy = (occupancy - rays) & rays
			}
		}
	}
	check("rook", &rookDirections, GetRookAttacks)
	check("bishop", &bishopDirections, GetBishopAttacks)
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
