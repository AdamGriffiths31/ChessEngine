package board

type magicEntry struct {
	mask   Bitboard
	magic  uint64
	shift  int
	offset int
}

var (
	rookMagics, bishopMagics   [64]magicEntry
	rookAttacks, bishopAttacks []Bitboard
)

var (
	rookDirections   = [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
	bishopDirections = [4][2]int{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}}
)

var rookMagicNumbers = [64]uint64{
	0x8a80104000800020, 0x140002000100040, 0x2801880a0017001, 0x100081001000420,
	0x200020010080420, 0x3001c0002010008, 0x8480008002000100, 0x2080088004402900,
	0x800098204000, 0x2024401000200040, 0x100802000801000, 0x120800800801000,
	0x208808088000400, 0x2802200800400, 0x2200800100020080, 0x801000060821100,
	0x80044006422000, 0x100808020004000, 0x12108a0010204200, 0x140848010000802,
	0x481828014002800, 0x8094004002004100, 0x4010040010010802, 0x20008806104,
	0x100400080208000, 0x2040002120081000, 0x21200680100081, 0x20100080080080,
	0x2000a00200410, 0x20080800400, 0x80088400100102, 0x80004600042881,
	0x4040008040800020, 0x440003000200801, 0x4200011004500, 0x188020010100100,
	0x14800401802800, 0x2080040080800200, 0x124080204001001, 0x200046502000484,
	0x480400080088020, 0x1000422010034000, 0x30200100110040, 0x100021010009,
	0x2002080100110004, 0x202008004008002, 0x20020004010100, 0x2048440040820001,
	0x101002200408200, 0x40802000401080, 0x4008142004410100, 0x2060820c0120200,
	0x1001004080100, 0x20c020080040080, 0x2935610830022400, 0x44440041009200,
	0x280001040802101, 0x2100190040002085, 0x80c0084100102001, 0x4024081001000421,
	0x20030a0244872, 0x12001008414402, 0x2006104900a0804, 0x1004081002402,
}

var bishopMagicNumbers = [64]uint64{
	0x89a1121896040240, 0x2004844802002010, 0x2068080051921000, 0x62880a0220200808,
	0x4042004000000, 0x100822020200011, 0xc00444222012000a, 0x28808801216001,
	0x400492088408100, 0x201c401040c0084, 0x840800910a0010, 0x82080240060,
	0x2000840504006000, 0x30010c4108405004, 0x1008005410080802, 0x8144042209100900,
	0x208081020014400, 0x4800201208ca00, 0xf18140408012008, 0x1004002802102001,
	0x841000820080811, 0x40200200a42008, 0x800054042000, 0x88010400410c9000,
	0x520040470104290, 0x1004040051500081, 0x2002081833080021, 0x400c00c010142,
	0x941408200c002000, 0x658810000806011, 0x188071040440a00, 0x4800404002011c00,
	0x104442040404200, 0x511080202091021, 0x4022401120400, 0x80c0040400080120,
	0x8040010040820802, 0x480810700020090, 0x102008e00040242, 0x809005202050100,
	0x8002024220104080, 0x431008804142000, 0x19001802081400, 0x200014208040080,
	0x3308082008200100, 0x41010500040c020, 0x4012020c04210308, 0x208220a202004080,
	0x111040120082000, 0x6803040141280a00, 0x2101004202410000, 0x8200000041108022,
	0x21082088000, 0x2410204010040, 0x40100400809000, 0x822088220820214,
	0x40808090012004, 0x910224040218c9, 0x402814422015008, 0x90014004842410,
	0x1000042304105, 0x10008830412a00, 0x2520081090008908, 0x40102000a0a60140,
}

func init() {
	rookAttacks = initMagics(&rookMagics, &rookMagicNumbers, &rookDirections)
	bishopAttacks = initMagics(&bishopMagics, &bishopMagicNumbers, &bishopDirections)
}

// initMagics fills entries and returns the attack table they index.
func initMagics(entries *[64]magicEntry, numbers *[64]uint64, dirs *[4][2]int) []Bitboard {
	offset := 0
	for square := range entries {
		mask := relevantOccupancy(square, dirs)
		bits := mask.PopCount()
		entries[square] = magicEntry{mask: mask, magic: numbers[square], shift: 64 - bits, offset: offset}
		offset += 1 << bits
	}

	table := make([]Bitboard, offset)
	for square := range entries {
		e := &entries[square]
		for i := range 1 << (64 - e.shift) {
			occupancy := indexToOccupancy(i, e.mask)
			table[magicIndex(e, occupancy)] = rayAttacks(square, occupancy, dirs)
		}
	}
	return table
}

func onBoard(file, rank int) bool {
	return file >= 0 && file <= 7 && rank >= 0 && rank <= 7
}

// rayAttacks walks each direction from square, stopping after the first
// occupied square.
func rayAttacks(square int, occupancy Bitboard, dirs *[4][2]int) Bitboard {
	var attacks Bitboard
	file, rank := SquareToFileRank(square)
	for _, d := range dirs {
		for f, r := file+d[0], rank+d[1]; onBoard(f, r); f, r = f+d[0], r+d[1] {
			target := FileRankToSquare(f, r)
			attacks = attacks.SetBit(target)
			if occupancy.HasBit(target) {
				break
			}
		}
	}
	return attacks
}

// relevantOccupancy is every ray square that can block, which excludes the
// board edge each ray ends on.
func relevantOccupancy(square int, dirs *[4][2]int) Bitboard {
	var mask Bitboard
	file, rank := SquareToFileRank(square)
	for _, d := range dirs {
		for f, r := file+d[0], rank+d[1]; onBoard(f+d[0], r+d[1]); f, r = f+d[0], r+d[1] {
			mask = mask.SetBit(FileRankToSquare(f, r))
		}
	}
	return mask
}

func indexToOccupancy(index int, mask Bitboard) Bitboard {
	var occupancy Bitboard
	bits := mask.BitList()

	for i := range bits {
		if (index & (1 << i)) != 0 {
			occupancy = occupancy.SetBit(bits[i])
		}
	}

	return occupancy
}

func magicIndex(e *magicEntry, occupancy Bitboard) int {
	return e.offset + int(((occupancy&e.mask)*Bitboard(e.magic))>>e.shift)
}

// GetRookAttacks returns rook attacks for a given square and occupancy
func GetRookAttacks(square int, occupancy Bitboard) Bitboard {
	if square < 0 || square > 63 {
		return 0
	}
	return rookAttacks[magicIndex(&rookMagics[square], occupancy)]
}

// GetBishopAttacks returns bishop attacks for a given square and occupancy
func GetBishopAttacks(square int, occupancy Bitboard) Bitboard {
	if square < 0 || square > 63 {
		return 0
	}
	return bishopAttacks[magicIndex(&bishopMagics[square], occupancy)]
}

// GetQueenAttacks returns queen attacks for a given square and occupancy
func GetQueenAttacks(square int, occupancy Bitboard) Bitboard {
	return GetRookAttacks(square, occupancy) | GetBishopAttacks(square, occupancy)
}
