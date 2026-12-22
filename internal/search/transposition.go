package search

import (
	"math"
	"unsafe"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
)

// EntryType represents the type of transposition table entry
type EntryType uint8

// Entry type constants for transposition table entries
const (
	EntryExact EntryType = iota
	EntryLowerBound
	EntryUpperBound
)

const (
	ttAgePenalty = 8

	// The low two bits of TypeAge hold the entry type, the rest the search age.
	ttTypeMask = 0x3
	ttAgeShift = 2
	ttAgeMask  = 0x3F
)

func isMateScore(score eval.EvaluationScore) bool {
	return score >= eval.MateScore-MateDistanceThreshold || score <= -eval.MateScore+MateDistanceThreshold
}

// MateMoves returns the mate distance in moves encoded by score.
// ok is false when score is not a mate score; zero can still be a mate.
func MateMoves(score int) (moves int, ok bool) {
	mate := int(eval.MateScore)
	switch {
	case score >= mate-MateDistanceThreshold:
		return (mate - score + 1) / 2, true
	case score <= -mate+MateDistanceThreshold:
		return -((mate + score) / 2), true
	default:
		return 0, false
	}
}

func scoreToTT(score eval.EvaluationScore, ply int) eval.EvaluationScore {
	if score >= eval.MateScore-MateDistanceThreshold {
		return score + eval.EvaluationScore(ply)
	}
	if score <= -eval.MateScore+MateDistanceThreshold {
		return score - eval.EvaluationScore(ply)
	}
	return score
}

func scoreFromTT(score eval.EvaluationScore, ply int) eval.EvaluationScore {
	return scoreToTT(score, -ply)
}

// TranspositionEntry represents a single entry in the transposition table.
type TranspositionEntry struct {
	Hash    uint64
	Move    uint32
	Score   eval.EvaluationScore
	Depth   uint8
	TypeAge uint8
}

// TranspositionTable implements a hash table for storing search results
type TranspositionTable struct {
	table                       []TranspositionEntry
	mask                        uint64
	hits, misses                uint64
	collisions, secondBucketUse uint64
	totalStores                 uint64
	age                         uint32
}

// NewTranspositionTable creates a new transposition table with the given size in MB
func NewTranspositionTable(sizeMB int) *TranspositionTable {
	entrySize := uint64(unsafe.Sizeof(TranspositionEntry{}))
	numEntries := (uint64(sizeMB) * 1024 * 1024) / entrySize

	size := uint64(1)
	for size*2 <= numEntries {
		size *= 2
	}

	return &TranspositionTable{
		table: make([]TranspositionEntry, size),
		mask:  size - 1,
	}
}

// Clear clears all entries in the transposition table
func (tt *TranspositionTable) Clear() {
	clear(tt.table)

	*tt = TranspositionTable{table: tt.table, mask: tt.mask}
}

func packDepth(depth int) uint8 {
	return uint8(min(max(depth, 0), math.MaxUint8))
}

func packTypeAge(entryType EntryType, age uint32) uint8 {
	return uint8(entryType)&ttTypeMask | uint8(age&ttAgeMask)<<ttAgeShift
}

// The existing 32-bit slot has room for a byte per square, the promotion
// piece and flags. As before, a promotion supersedes the capture flag.
const (
	captureFlag uint32 = 1 << (24 + iota)
	enPassantFlag
	castlingFlag
)

func packMove(move board.Move) uint32 {
	packed := uint32(move.From.Index()) | uint32(move.To.Index())<<8 | uint32(move.Promotion)<<16
	if move.HasPromotion() {
		return packed
	}
	switch {
	case move.IsCastling:
		packed |= castlingFlag
	case move.IsCapture:
		packed |= captureFlag
		if move.IsEnPassant {
			packed |= enPassantFlag
		}
	}
	return packed
}

func unpackMove(packed uint32) board.Move {
	return board.Move{
		From:        board.NewSquare(board.SquareToFileRank(int(uint8(packed)))),
		To:          board.NewSquare(board.SquareToFileRank(int(uint8(packed >> 8)))),
		Promotion:   board.Piece(packed >> 16),
		IsCapture:   packed&captureFlag != 0,
		IsEnPassant: packed&enPassantFlag != 0,
		IsCastling:  packed&castlingFlag != 0,
	}
}

// Store stores a position in the transposition table using two-bucket collision resolution.
// A position already in the table keeps its deeper result, refreshed to the current age.
// A new position takes an empty bucket, or else evicts the bucket worth less.
func (tt *TranspositionTable) Store(hash uint64, depth int, score eval.EvaluationScore,
	entryType EntryType, bestMove board.Move) {

	first := &tt.table[hash&tt.mask]
	second := &tt.table[(hash+1)&tt.mask]

	target := second
	switch {
	case first.Hash == hash:
		target = first
	case second.Hash == hash:
	case first.Hash == 0:
		target = first
	case second.Hash == 0:
		tt.collisions++
	default:
		tt.collisions += 2
		if tt.keepValue(first) <= tt.keepValue(second) {
			target = first
		}
	}

	if target.Hash == hash && depth < target.GetDepth() {
		tt.refreshAge(target)
		return
	}

	tt.storeEntry(target, hash, depth, score, entryType, bestMove)
	tt.totalStores++
	if target == second {
		tt.secondBucketUse++
	}
}

func (tt *TranspositionTable) storeEntry(entry *TranspositionEntry, hash uint64, depth int,
	score eval.EvaluationScore, entryType EntryType, bestMove board.Move) {
	if entry.Hash != hash || bestMove.IsValid() {
		entry.Move = packMove(bestMove)
	}
	entry.Hash = hash
	entry.Score = score
	entry.Depth = packDepth(depth)
	entry.TypeAge = packTypeAge(entryType, tt.age)
}

func (tt *TranspositionTable) refreshAge(entry *TranspositionEntry) {
	entry.TypeAge = packTypeAge(entry.GetType(), tt.age)
}

func (tt *TranspositionTable) keepValue(entry *TranspositionEntry) int {
	age := uint32(entry.TypeAge >> ttAgeShift)
	return entry.GetDepth() - ttAgePenalty*int((tt.age-age)&ttAgeMask)
}

// Probe looks up a position in the transposition table using two-bucket collision resolution
func (tt *TranspositionTable) Probe(hash uint64) (*TranspositionEntry, bool) {
	for _, index := range [2]uint64{hash & tt.mask, (hash + 1) & tt.mask} {
		entry := &tt.table[index]
		if entry.Hash != 0 && entry.Hash == hash {
			if (hash & 0xFF) == 0 {
				tt.hits += 256
			}
			return entry, true
		}
	}

	if (hash & 0xFF) == 0 {
		tt.misses += 256
	}
	return nil, false
}

// GetDepth extracts depth from a transposition entry
func (entry *TranspositionEntry) GetDepth() int {
	return int(entry.Depth)
}

// GetType extracts the entry type from a transposition entry
func (entry *TranspositionEntry) GetType() EntryType {
	return EntryType(entry.TypeAge & ttTypeMask)
}

// GetMove extracts the move from a transposition entry
func (entry *TranspositionEntry) GetMove() board.Move {
	return unpackMove(entry.Move)
}

// IncrementAge increments the age counter (call at start of each search)
func (tt *TranspositionTable) IncrementAge() {
	tt.age++
}

// TTStats aggregates all transposition table statistics: basic hit/miss
// counters and two-bucket collision resolution stats.
type TTStats struct {
	Hits, Misses                uint64
	Collisions, SecondBucketUse uint64
	HitRate                     float64
	SecondBucketRate            float64
}

// Stats returns aggregated statistics about table usage: hit/miss counts and
// two-bucket collision resolution.
func (tt *TranspositionTable) Stats() TTStats {
	return TTStats{
		Hits: tt.hits, Misses: tt.misses, Collisions: tt.collisions, SecondBucketUse: tt.secondBucketUse,
		HitRate:          100 * ratio(tt.hits, tt.hits+tt.misses),
		SecondBucketRate: 100 * ratio(tt.secondBucketUse, tt.totalStores),
	}
}

func (entry *TranspositionEntry) applyBounds(ply int, alpha, beta eval.EvaluationScore) (eval.EvaluationScore, eval.EvaluationScore, eval.EvaluationScore, bool) {
	ttScore := scoreFromTT(entry.Score, ply)
	switch entry.GetType() {
	case EntryExact:
		return ttScore, alpha, beta, true
	case EntryLowerBound:
		if ttScore >= beta {
			return ttScore, alpha, beta, true
		}
		alpha = max(alpha, ttScore)
	case EntryUpperBound:
		if ttScore <= alpha {
			return ttScore, alpha, beta, true
		}
		beta = min(beta, ttScore)
	}
	return 0, alpha, beta, false
}

// refineEval replaces a static eval with the stored search score when the bound
// shows that the score is closer to the truth. The entry's depth is irrelevant,
// since any search beats a static eval.
func (entry *TranspositionEntry) refineEval(ply int, staticEval eval.EvaluationScore) eval.EvaluationScore {
	score := scoreFromTT(entry.Score, ply)
	if isMateScore(score) {
		return staticEval
	}
	switch entry.GetType() {
	case EntryLowerBound:
		return max(staticEval, score)
	case EntryUpperBound:
		return min(staticEval, score)
	}
	return score
}

func (m *searchState) storeTT(hash uint64, depth, ply int, originalAlpha, beta, bestScore eval.EvaluationScore, move board.Move) {
	if m.transpositionTable == nil || m.cancelled {
		return
	}
	var entryType EntryType
	switch {
	case bestScore <= originalAlpha:
		entryType = EntryUpperBound
	case bestScore >= beta:
		entryType = EntryLowerBound
	default:
		entryType = EntryExact
	}
	m.transpositionTable.Store(hash, depth, scoreToTT(bestScore, ply), entryType, move)
}
