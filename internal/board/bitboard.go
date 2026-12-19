// Package board provides chess board representation using bitboards.
package board

import "math/bits"

// Bitboard is a set of squares: bit 0 is a1, bit 63 is h8.
type Bitboard uint64

// BitboardColor represents the color for bitboard operations
type BitboardColor int

// Bitboard colors for attack and occupancy queries.
const (
	BitboardWhite BitboardColor = iota
	BitboardBlack
)

// Squares named by castling and fianchetto code.
const (
	A1 = 0
	C1 = 2
	D1 = 3
	E1 = 4
	F1 = 5
	G1 = 6
	H1 = 7
	B2 = 9
	G2 = 14
	A8 = 56
	C8 = 58
	D8 = 59
	E8 = 60
	F8 = 61
	G8 = 62
	H8 = 63
)

// SetBit sets the bit at the given square
func (b Bitboard) SetBit(square int) Bitboard {
	return b | (1 << square)
}

// ClearBit clears the bit at the given square
func (b Bitboard) ClearBit(square int) Bitboard {
	return b &^ (1 << square)
}

// HasBit returns true if the bit at the given square is set
func (b Bitboard) HasBit(square int) bool {
	return (b & (1 << square)) != 0
}

// PopCount returns the number of set bits in the bitboard
func (b Bitboard) PopCount() int {
	return bits.OnesCount64(uint64(b))
}

// LSB returns the index of the least significant bit (rightmost 1 bit)
// Returns -1 if the bitboard is empty
func (b Bitboard) LSB() int {
	if b == 0 {
		return -1
	}
	return bits.TrailingZeros64(uint64(b))
}

// MSB returns the index of the most significant bit (leftmost 1 bit)
// Returns -1 if the bitboard is empty
func (b Bitboard) MSB() int {
	if b == 0 {
		return -1
	}
	return 63 - bits.LeadingZeros64(uint64(b))
}

// PopLSB returns the LSB index and a new bitboard with that bit cleared
// Returns -1 and the original bitboard if empty
func (b Bitboard) PopLSB() (int, Bitboard) {
	if b == 0 {
		return -1, b
	}
	return b.LSB(), b & (b - 1)
}

// FileRankToSquare converts file (0-7) and rank (0-7) to square index (0-63)
func FileRankToSquare(file, rank int) int {
	return rank*8 + file
}

// SquareToFileRank converts square index (0-63) to file (0-7) and rank (0-7)
func SquareToFileRank(square int) (file, rank int) {
	return square % 8, square / 8
}

// File and rank masks for quick operations
var (
	FileA = Bitboard(0x0101010101010101)
	FileH = Bitboard(0x8080808080808080)

	Rank1 = Bitboard(0x00000000000000FF)
)

// FileMask returns the file mask for a given file (0-7)
func FileMask(file int) Bitboard {
	return FileA << file
}

// RankMask returns the rank mask for a given rank (0-7)
func RankMask(rank int) Bitboard {
	return Rank1 << (rank * 8)
}

// BitList returns a slice of square indices where bits are set
func (b Bitboard) BitList() []int {
	var squares []int
	temp := b
	for temp != 0 {
		square, newTemp := temp.PopLSB()
		squares = append(squares, square)
		temp = newTemp
	}
	return squares
}

// ShiftNorth shifts the bitboard north (towards rank 8)
func (b Bitboard) ShiftNorth() Bitboard {
	return b << 8
}

// ShiftSouth shifts the bitboard south (towards rank 1)
func (b Bitboard) ShiftSouth() Bitboard {
	return b >> 8
}

// ShiftEast shifts the bitboard east (towards h-file), masking off h-file wrap
func (b Bitboard) ShiftEast() Bitboard {
	return (b << 1) &^ FileA
}

// ShiftWest shifts the bitboard west (towards a-file), masking off a-file wrap
func (b Bitboard) ShiftWest() Bitboard {
	return (b >> 1) &^ FileH
}

// ShiftNorthEast shifts the bitboard northeast
func (b Bitboard) ShiftNorthEast() Bitboard {
	return (b << 9) &^ FileA
}

// ShiftNorthWest shifts the bitboard northwest
func (b Bitboard) ShiftNorthWest() Bitboard {
	return (b << 7) &^ FileH
}

// ShiftSouthEast shifts the bitboard southeast
func (b Bitboard) ShiftSouthEast() Bitboard {
	return (b >> 7) &^ FileA
}

// ShiftSouthWest shifts the bitboard southwest
func (b Bitboard) ShiftSouthWest() Bitboard {
	return (b >> 9) &^ FileH
}

// OppositeBitboardColor returns the opposite color
func OppositeBitboardColor(color BitboardColor) BitboardColor {
	return color ^ 1
}
