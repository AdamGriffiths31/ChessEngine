package search

import (
	"testing"
	"unsafe"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
)

func TestTranspositionEntrySize(t *testing.T) {
	const wantSize = 16
	if size := unsafe.Sizeof(TranspositionEntry{}); size != wantSize {
		t.Errorf("TranspositionEntry size = %d bytes, want %d", size, wantSize)
	}
}

func TestTranspositionTableEntryCount(t *testing.T) {
	const sizeMB = 8
	tt := NewTranspositionTable(sizeMB)

	budgetBytes := uint64(sizeMB) * 1024 * 1024
	entrySize := uint64(unsafe.Sizeof(TranspositionEntry{}))
	usedBytes := uint64(len(tt.table)) * entrySize

	if usedBytes > budgetBytes {
		t.Errorf("table uses %d bytes, exceeds %dMB budget", usedBytes, sizeMB)
	}
	if usedBytes*2 <= budgetBytes {
		t.Errorf("table uses only %d of %d budget bytes; entry size constant likely stale", usedBytes, budgetBytes)
	}
}

func TestStoreProbeRoundTrip_AllEntryTypes(t *testing.T) {
	tests := []struct {
		name      string
		entryType EntryType
	}{
		{"exact", EntryExact},
		{"lower bound", EntryLowerBound},
		{"upper bound", EntryUpperBound},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tt := NewTranspositionTable(1)
			hash := uint64(0xC0FFEE00 + i)
			depth := 7 + i
			score := eval.EvaluationScore(111 + i)
			move := board.Move{From: sq(i%8, 1), To: sq((i+2)%8, 3), Promotion: board.Empty, IsCapture: i%2 == 0}

			tt.Store(hash, depth, score, tc.entryType, move)

			entry, found := tt.Probe(hash)
			if !found {
				t.Fatalf("Probe(%d) did not find the entry just stored", hash)
			}
			if entry.Hash != hash {
				t.Errorf("Hash = %d, want %d", entry.Hash, hash)
			}
			if entry.GetDepth() != depth {
				t.Errorf("GetDepth() = %d, want %d", entry.GetDepth(), depth)
			}
			if entry.GetType() != tc.entryType {
				t.Errorf("GetType() = %v, want %v", entry.GetType(), tc.entryType)
			}
			if entry.Score != score {
				t.Errorf("Score = %d, want %d", entry.Score, score)
			}
			if got := entry.GetMove(); got.From != move.From || got.To != move.To || got.IsCapture != move.IsCapture {
				t.Errorf("GetMove() = %+v, want From/To/IsCapture matching %+v", got, move)
			}
		})
	}
}

//nolint:gocyclo
func TestProbeTT_BoundBasedCutoffDecisions(t *testing.T) {
	newEngineWithEntry := func(depth int, score eval.EvaluationScore, entryType EntryType, move board.Move) (*searchState, uint64) {
		engine := &searchState{MinimaxEngine: NewMinimaxEngine()}
		engine.SetTranspositionTableSize(1)
		hash := uint64(42)
		engine.transpositionTable.Store(hash, depth, score, entryType, move)
		return engine, hash
	}
	storedMove := board.Move{From: sq(1, 1), To: sq(1, 3), Promotion: board.Empty}

	t.Run("exact entry always cuts off and leaves bounds untouched", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 250, EntryExact, storedMove)

		ttMove, score, alphaOut, betaOut, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if !done {
			t.Fatal("expected EntryExact to cut off")
		}
		if score != 250 {
			t.Errorf("score = %d, want 250", score)
		}
		if alphaOut != 100 || betaOut != 200 {
			t.Errorf("bounds = (%d,%d), want unchanged (100,200)", alphaOut, betaOut)
		}
		if ttMove != storedMove {
			t.Errorf("ttMove = %+v, want %+v", ttMove, storedMove)
		}
		if got := engine.stats.TTCutoffs; got != 1 {
			t.Errorf("TTCutoffs = %d, want 1", got)
		}
		if got := engine.stats.PVNodes; got != 1 {
			t.Errorf("PVNodes = %d, want 1 (an exact TT entry resolves the node's true score)", got)
		}
	})

	t.Run("lower bound cuts off when score reaches beta", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 300, EntryLowerBound, storedMove)

		_, score, _, _, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if !done {
			t.Fatal("expected EntryLowerBound with score >= beta to cut off")
		}
		if score != 300 {
			t.Errorf("score = %d, want 300", score)
		}
		if got := engine.stats.TTCutoffs; got != 1 {
			t.Errorf("TTCutoffs = %d, want 1 (lower-bound cutoff must count)", got)
		}
		if got := engine.stats.CutNodes; got != 1 {
			t.Errorf("CutNodes = %d, want 1 (a lower-bound cutoff is a fail-high)", got)
		}
	})

	t.Run("lower bound narrows alpha without cutting off when between bounds", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 150, EntryLowerBound, storedMove)

		_, _, alphaOut, betaOut, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if done {
			t.Fatal("expected no cutoff when lower-bound score is below beta")
		}
		if alphaOut != 150 {
			t.Errorf("alphaOut = %d, want 150 (raised to the lower-bound score)", alphaOut)
		}
		if betaOut != 200 {
			t.Errorf("betaOut = %d, want unchanged 200", betaOut)
		}
	})

	t.Run("lower bound leaves alpha alone when score does not exceed it", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 50, EntryLowerBound, storedMove)

		_, _, alphaOut, _, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if done {
			t.Fatal("expected no cutoff")
		}
		if alphaOut != 100 {
			t.Errorf("alphaOut = %d, want unchanged 100", alphaOut)
		}
	})

	t.Run("upper bound cuts off when score falls to alpha WITHOUT counting as a TTCutoff", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 50, EntryUpperBound, storedMove)

		_, score, _, _, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if !done {
			t.Fatal("expected EntryUpperBound with score <= alpha to cut off")
		}
		if score != 50 {
			t.Errorf("score = %d, want 50", score)
		}
		if got := engine.stats.TTCutoffs; got != 0 {
			t.Errorf("TTCutoffs = %d, want 0 (upper-bound cutoff is not counted, unlike exact/lower)", got)
		}
		if got := engine.stats.TTHits; got != 1 {
			t.Errorf("TTHits = %d, want 1", got)
		}
		if got := engine.stats.AllNodes; got != 1 {
			t.Errorf("AllNodes = %d, want 1 (an upper-bound cutoff is a fail-low, counted despite not being a TTCutoff)", got)
		}
	})

	t.Run("upper bound narrows beta without cutting off when between bounds", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 150, EntryUpperBound, storedMove)

		_, _, alphaOut, betaOut, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if done {
			t.Fatal("expected no cutoff when upper-bound score is above alpha")
		}
		if betaOut != 150 {
			t.Errorf("betaOut = %d, want 150 (lowered to the upper-bound score)", betaOut)
		}
		if alphaOut != 100 {
			t.Errorf("alphaOut = %d, want unchanged 100", alphaOut)
		}
	})

	t.Run("upper bound leaves beta alone when score does not fall below it", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 250, EntryUpperBound, storedMove)

		_, _, _, betaOut, done := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if done {
			t.Fatal("expected no cutoff")
		}
		if betaOut != 200 {
			t.Errorf("betaOut = %d, want unchanged 200", betaOut)
		}
	})

	t.Run("entry shallower than requested depth is not used for cutoff or narrowing", func(t *testing.T) {
		engine, hash := newEngineWithEntry(2, 300, EntryLowerBound, storedMove)

		ttMove, _, alphaOut, betaOut, done := engine.probeTT(engine.lookupTT(hash), 5, 0, 100, 200)

		if done {
			t.Fatal("expected shallow entry not to cut off a deeper request")
		}
		if alphaOut != 100 || betaOut != 200 {
			t.Errorf("bounds = (%d,%d), want unchanged (100,200)", alphaOut, betaOut)
		}
		if ttMove != storedMove {
			t.Errorf("ttMove = %+v, want %+v (TT move still returned for ordering)", ttMove, storedMove)
		}
		if got := engine.stats.TTCutoffs; got != 0 {
			t.Errorf("TTCutoffs = %d, want 0", got)
		}
		if got := engine.stats.TTHits; got != 1 {
			t.Errorf("TTHits = %d, want 1 (still counts as a hit)", got)
		}
	})

	t.Run("invalid stored move is sanitized to the zero move", func(t *testing.T) {
		engine, hash := newEngineWithEntry(4, 250, EntryExact, board.Move{})

		ttMove, _, _, _, _ := engine.probeTT(engine.lookupTT(hash), 4, 0, 100, 200)

		if ttMove != (board.Move{}) {
			t.Errorf("ttMove = %+v, want zero value", ttMove)
		}
	})

	t.Run("miss leaves bounds untouched and reports not done", func(t *testing.T) {
		engine := &searchState{MinimaxEngine: NewMinimaxEngine()}
		engine.SetTranspositionTableSize(1)

		ttMove, score, alphaOut, betaOut, done := engine.probeTT(engine.lookupTT(0xDEADBEEF), 4, 0, 100, 200)

		if done {
			t.Fatal("expected a miss on an empty table")
		}
		if score != 0 {
			t.Errorf("score = %d, want 0 on a miss", score)
		}
		if alphaOut != 100 || betaOut != 200 {
			t.Errorf("bounds = (%d,%d), want unchanged (100,200)", alphaOut, betaOut)
		}
		if ttMove != (board.Move{}) {
			t.Errorf("ttMove = %+v, want zero value on a miss", ttMove)
		}
	})
}

func TestScoreToFromTT_MateDistanceRoundTrip(t *testing.T) {
	plies := []int{0, 1, 5, 30}
	mateScores := []eval.EvaluationScore{
		eval.MateScore,
		eval.MateScore - 1,
		eval.MateScore - 49,
		-eval.MateScore,
		-eval.MateScore + 1,
		-eval.MateScore + 49,
	}

	for _, ply := range plies {
		for _, s := range mateScores {
			stored := scoreToTT(s, ply)
			back := scoreFromTT(stored, ply)
			if back != s {
				t.Errorf("ply=%d score=%d: round trip gave %d via stored=%d", ply, s, back, stored)
			}

			if s > 0 {
				if want := s + eval.EvaluationScore(ply); stored != want {
					t.Errorf("ply=%d score=%d: scoreToTT = %d, want %d (score+ply)", ply, s, stored, want)
				}
			} else {
				if want := s - eval.EvaluationScore(ply); stored != want {
					t.Errorf("ply=%d score=%d: scoreToTT = %d, want %d (score-ply)", ply, s, stored, want)
				}
			}
		}
	}
}

func TestStore_SameHashKeepsMoveWhenNewResultHasNone(t *testing.T) {
	tt := NewTranspositionTable(1)
	hash := uint64(778)
	move := board.Move{From: sq(4, 1), To: sq(4, 3), Promotion: board.Empty}

	tt.Store(hash, 0, 100, EntryLowerBound, move)
	tt.Store(hash, 0, 120, EntryExact, board.Move{})

	entry, found := tt.Probe(hash)
	if !found || entry.Score != 120 {
		t.Fatalf("same-depth store did not replace: entry=%+v found=%v", entry, found)
	}
	if got := entry.GetMove(); got.From != move.From || got.To != move.To {
		t.Errorf("GetMove() = %+v, want the earlier move %+v kept", got, move)
	}
}

func TestStore_ShallowerSameHashRefreshesAge(t *testing.T) {
	tt := NewTranspositionTable(1)
	hash := uint64(779)

	tt.Store(hash, 6, 100, EntryExact, board.Move{})
	tt.IncrementAge()
	tt.Store(hash, 2, 999, EntryExact, board.Move{})

	entry, found := tt.Probe(hash)
	if !found || entry.Score != 100 || entry.GetDepth() != 6 {
		t.Fatalf("deeper entry was not kept: entry=%+v found=%v", entry, found)
	}
	if got := tt.keepValue(entry); got != 6 {
		t.Errorf("keepValue = %d, want 6 (age refreshed to current)", got)
	}
}

func TestStore_SameHashGatedByDepthOnly(t *testing.T) {
	tt := NewTranspositionTable(1)
	hash := uint64(777)

	tt.Store(hash, 3, 100, EntryExact, board.Move{})

	tt.Store(hash, 2, 999, EntryExact, board.Move{})
	entry, found := tt.Probe(hash)
	if !found || entry.Score != 100 || entry.GetDepth() != 3 {
		t.Fatalf("shallower same-hash store replaced a deeper entry: entry=%+v found=%v", entry, found)
	}

	tt.Store(hash, 5, 555, EntryExact, board.Move{})
	entry, found = tt.Probe(hash)
	if !found || entry.Score != 555 || entry.GetDepth() != 5 {
		t.Fatalf("deeper same-hash store did not replace: entry=%+v found=%v", entry, found)
	}
}

func TestStore_CollisionEvictsShallowerEntryOfSameAge(t *testing.T) {
	tt := NewTranspositionTable(1)
	tableSize := tt.mask + 1

	hashA := uint64(5)
	hashB := hashA + tableSize
	hashC := hashA + 2*tableSize

	tt.Store(hashA, 5, 100, EntryExact, board.Move{})
	tt.Store(hashB, 1, 200, EntryExact, board.Move{})

	entryA, foundA := tt.Probe(hashA)
	if !foundA || entryA.Score != 100 {
		t.Fatalf("hashA was evicted while a bucket was empty: found=%v entry=%+v", foundA, entryA)
	}
	entryB, foundB := tt.Probe(hashB)
	if !foundB || entryB.Score != 200 {
		t.Fatalf("hashB was not stored anywhere: found=%v entry=%+v", foundB, entryB)
	}
	if tt.Stats().Collisions == 0 {
		t.Fatalf("expected the hashA/hashB collision to be counted, collisions=%d", tt.Stats().Collisions)
	}

	tt.Store(hashC, 3, 300, EntryExact, board.Move{})

	if _, found := tt.Probe(hashA); !found {
		t.Error("deep hashA was evicted while a shallower entry shared its buckets")
	}
	if _, found := tt.Probe(hashB); found {
		t.Error("shallow hashB should have been evicted")
	}
	entryC, foundC := tt.Probe(hashC)
	if !foundC || entryC.Score != 300 {
		t.Fatalf("hashC was dropped: found=%v entry=%+v", foundC, entryC)
	}
}

func TestStore_CollisionNeverDropsNewDeepResult(t *testing.T) {
	tt := NewTranspositionTable(1)
	tableSize := tt.mask + 1

	hashA := uint64(6)
	hashB := hashA + tableSize
	hashC := hashA + 2*tableSize

	tt.Store(hashA, 0, 100, EntryExact, board.Move{})
	tt.Store(hashB, 0, 200, EntryExact, board.Move{})
	tt.Store(hashC, 9, 300, EntryExact, board.Move{})

	entryC, foundC := tt.Probe(hashC)
	if !foundC || entryC.Score != 300 {
		t.Fatalf("deep result lost to same-age quiescence entries: found=%v entry=%+v", foundC, entryC)
	}
}

func TestStore_OlderEntryEvictedBeforeDeeperOne(t *testing.T) {
	tt := NewTranspositionTable(1)
	tableSize := tt.mask + 1

	hashA := uint64(7)
	hashB := hashA + tableSize
	hashC := hashA + 2*tableSize

	tt.Store(hashA, 5, 100, EntryExact, board.Move{})

	tt.IncrementAge()
	tt.IncrementAge()

	tt.Store(hashB, 1, 200, EntryExact, board.Move{})
	tt.Store(hashC, 1, 300, EntryExact, board.Move{})

	if _, found := tt.Probe(hashA); found {
		t.Error("hashA from generation 0 survived; aging is frozen every other search")
	}
	if _, found := tt.Probe(hashB); !found {
		t.Error("current-generation hashB was evicted before the stale hashA")
	}
	entryC, foundC := tt.Probe(hashC)
	if !foundC || entryC.Score != 300 {
		t.Fatalf("hashC was not stored anywhere: found=%v entry=%+v", foundC, entryC)
	}
}

func TestStore_KeepsDepthsAboveFifteen(t *testing.T) {
	for _, tc := range []struct{ depth, want int }{{15, 15}, {16, 16}, {40, 40}, {255, 255}, {999, 255}} {
		tt := NewTranspositionTable(1)
		tt.Store(42, tc.depth, 100, EntryLowerBound, board.Move{})
		entry, found := tt.Probe(42)
		if !found || entry.GetDepth() != tc.want || entry.GetType() != EntryLowerBound {
			t.Errorf("stored depth %d: found=%v entry=%+v, want depth %d", tc.depth, found, entry, tc.want)
		}
	}
}

func TestKeepValue_DropsWithEverySearchAge(t *testing.T) {
	tt := NewTranspositionTable(1)
	tt.Store(42, 30, 100, EntryExact, board.Move{})
	entry, _ := tt.Probe(42)
	for searches := range 6 {
		if got, want := tt.keepValue(entry), 30-ttAgePenalty*searches; got != want {
			t.Errorf("after %d searches keepValue = %d, want %d", searches, got, want)
		}
		tt.IncrementAge()
	}
}

func TestRefineEval(t *testing.T) {
	const staticEval = 50
	tests := []struct {
		name      string
		score     eval.EvaluationScore
		entryType EntryType
		want      eval.EvaluationScore
	}{
		{"exact replaces", -20, EntryExact, -20},
		{"lower bound raises", 80, EntryLowerBound, 80},
		{"lower bound below the eval says nothing", 20, EntryLowerBound, staticEval},
		{"upper bound lowers", 20, EntryUpperBound, 20},
		{"upper bound above the eval says nothing", 80, EntryUpperBound, staticEval},
		{"winning mate is ignored", eval.MateScore - 5, EntryLowerBound, staticEval},
		{"losing mate is ignored", -eval.MateScore + 5, EntryUpperBound, staticEval},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tt := NewTranspositionTable(1)
			tt.Store(42, 3, tc.score, tc.entryType, board.Move{})
			entry, _ := tt.Probe(42)
			if got := entry.refineEval(0, staticEval); got != tc.want {
				t.Errorf("refineEval = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestUnpackMove_RoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input board.Move
		want  board.Move
	}{
		{
			name:  "plain quiet move",
			input: board.Move{From: sq(4, 1), To: sq(4, 3), Promotion: board.Empty},
			want:  board.Move{From: sq(4, 1), To: sq(4, 3), Promotion: board.Empty},
		},
		{
			name:  "plain capture (not en passant)",
			input: board.Move{From: sq(0, 0), To: sq(7, 7), Promotion: board.Empty, IsCapture: true},
			want:  board.Move{From: sq(0, 0), To: sq(7, 7), Promotion: board.Empty, IsCapture: true},
		},
		{
			name:  "en passant capture",
			input: board.Move{From: sq(4, 4), To: sq(3, 5), Promotion: board.Empty, IsCapture: true, IsEnPassant: true},
			want:  board.Move{From: sq(4, 4), To: sq(3, 5), Promotion: board.Empty, IsCapture: true, IsEnPassant: true},
		},
		{
			name:  "kingside castling (king two-square move)",
			input: board.Move{From: sq(4, 0), To: sq(6, 0), Promotion: board.Empty, IsCastling: true},
			want:  board.Move{From: sq(4, 0), To: sq(6, 0), Promotion: board.Empty, IsCastling: true},
		},
		{
			name:  "queenside castling (king two-square move)",
			input: board.Move{From: sq(4, 7), To: sq(2, 7), Promotion: board.Empty, IsCastling: true},
			want:  board.Move{From: sq(4, 7), To: sq(2, 7), Promotion: board.Empty, IsCastling: true},
		},
		{
			name:  "white promotion to queen",
			input: board.Move{From: sq(1, 6), To: sq(1, 7), Promotion: board.WhiteQueen},
			want:  board.Move{From: sq(1, 6), To: sq(1, 7), Promotion: board.WhiteQueen},
		},
		{
			name:  "white promotion to rook",
			input: board.Move{From: sq(1, 6), To: sq(1, 7), Promotion: board.WhiteRook},
			want:  board.Move{From: sq(1, 6), To: sq(1, 7), Promotion: board.WhiteRook},
		},
		{
			name:  "white promotion to bishop",
			input: board.Move{From: sq(1, 6), To: sq(1, 7), Promotion: board.WhiteBishop},
			want:  board.Move{From: sq(1, 6), To: sq(1, 7), Promotion: board.WhiteBishop},
		},
		{
			name:  "white promotion to knight (capturing)",
			input: board.Move{From: sq(1, 6), To: sq(2, 7), Promotion: board.WhiteKnight, IsCapture: true},
			want:  board.Move{From: sq(1, 6), To: sq(2, 7), Promotion: board.WhiteKnight},
		},
		{
			name:  "black promotion to queen",
			input: board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackQueen},
			want:  board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackQueen},
		},
		{
			name:  "black promotion to rook",
			input: board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackRook},
			want:  board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackRook},
		},
		{
			name:  "black promotion to bishop",
			input: board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackBishop},
			want:  board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackBishop},
		},
		{
			name:  "black promotion to knight",
			input: board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackKnight},
			want:  board.Move{From: sq(1, 1), To: sq(1, 0), Promotion: board.BlackKnight},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			packed := packMove(tc.input)
			got := unpackMove(packed)

			if got.From != tc.want.From {
				t.Errorf("From = %+v, want %+v", got.From, tc.want.From)
			}
			if got.To != tc.want.To {
				t.Errorf("To = %+v, want %+v", got.To, tc.want.To)
			}
			if got.IsCapture != tc.want.IsCapture {
				t.Errorf("IsCapture = %v, want %v", got.IsCapture, tc.want.IsCapture)
			}
			if got.IsCastling != tc.want.IsCastling {
				t.Errorf("IsCastling = %v, want %v", got.IsCastling, tc.want.IsCastling)
			}
			if got.IsEnPassant != tc.want.IsEnPassant {
				t.Errorf("IsEnPassant = %v, want %v", got.IsEnPassant, tc.want.IsEnPassant)
			}
			if got.Promotion != tc.want.Promotion {
				t.Errorf("Promotion = %v, want %v", got.Promotion, tc.want.Promotion)
			}
		})
	}
}
