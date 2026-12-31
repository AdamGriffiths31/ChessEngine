package board

func SquareToString(square int) string {
	file, rank := SquareToFileRank(square)
	return string(rune('a'+file)) + string(rune('1'+rank))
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

func bitboardOf(squares ...int) Bitboard {
	var bb Bitboard
	for _, sq := range squares {
		bb = bb.SetBit(sq)
	}
	return bb
}
