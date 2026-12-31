package book

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

const defaultBin = "default.bin"

func loadBook(t *testing.T, path string) *PolyglotBook {
	t.Helper()
	pb := &PolyglotBook{}
	if err := pb.LoadFromFile(path); err != nil {
		t.Fatalf("LoadFromFile(%s): %v", path, err)
	}
	return pb
}

func writeRawBook(t *testing.T, name string, entries []PolyglotEntry, trailing []byte) string {
	t.Helper()
	var buf bytes.Buffer
	for _, e := range entries {
		var record [PolyglotEntrySize]byte
		binary.BigEndian.PutUint64(record[0:], e.Hash)
		binary.BigEndian.PutUint16(record[8:], e.Move)
		binary.BigEndian.PutUint16(record[10:], e.Weight)
		buf.Write(record[:])
	}
	buf.Write(trailing)

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func startMoves(hash uint64) []PolyglotEntry {
	return []PolyglotEntry{
		{Hash: hash, Move: polyglotEncode(4, 1, 4, 3), Weight: 100},
		{Hash: hash, Move: polyglotEncode(3, 1, 3, 3), Weight: 80},
		{Hash: hash, Move: polyglotEncode(6, 0, 5, 2), Weight: 60},
	}
}

func startBook(t *testing.T) string {
	t.Helper()
	hash := GetPolyglotHash().HashPosition(testutil.MustFromFEN(t, board.StartFEN))
	entries := append([]PolyglotEntry{{Hash: 1, Move: polyglotEncode(4, 1, 4, 2)}}, startMoves(hash)...)
	return writeRawBook(t, "start.bin", entries, nil)
}

func TestPolyglotBook_LoadFromFile(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		wantEntries int
	}{
		{"empty", writeRawBook(t, "empty.bin", nil, nil), 0},
		{"single_entry", writeRawBook(t, "single.bin", []PolyglotEntry{{Hash: 1, Move: 1}}, nil), 1},
		{"start_position_book", startBook(t), 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pb := loadBook(t, tt.path)
			if got := len(pb.entries); got != tt.wantEntries {
				t.Errorf("entries = %d, want %d", got, tt.wantEntries)
			}
		})
	}
}

func TestPolyglotBook_LoadFromFileRejectsBadFiles(t *testing.T) {
	sorted := []PolyglotEntry{{Hash: 1, Move: 1}, {Hash: 2, Move: 1}}
	unsorted := []PolyglotEntry{{Hash: 2, Move: 1}, {Hash: 1, Move: 1}}

	tests := []struct {
		name    string
		path    string
		wantErr error
	}{
		{"missing_file", "testdata/does-not-exist.bin", nil},
		{"size_not_multiple_of_16", writeRawBook(t, "ragged.bin", sorted, []byte{0xFF}), ErrInvalidBookFile},
		{"entries_not_sorted_by_hash", writeRawBook(t, "unsorted.bin", unsorted, nil), ErrInvalidBookFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := new(PolyglotBook).LoadFromFile(tt.path)
			if err == nil {
				t.Fatal("LoadFromFile succeeded, want an error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPolyglotBook_LookupMoveFromFile(t *testing.T) {
	pb := loadBook(t, startBook(t))
	b := testutil.MustFromFEN(t, board.StartFEN)
	hash := GetPolyglotHash().HashPosition(b)

	moves := pb.LookupMove(hash, b)
	want := []struct {
		from, to string
		weight   uint16
	}{
		{"e2", "e4", 100},
		{"d2", "d4", 80},
		{"g1", "f3", 60},
	}
	if len(moves) != len(want) {
		t.Fatalf("got %d moves, want %d", len(moves), len(want))
	}
	for i, w := range want {
		got := moves[i]
		if got.Move.From.String() != w.from || got.Move.To.String() != w.to || got.Weight != w.weight {
			t.Errorf("move %d = %s%s w%d, want %s%s w%d", i,
				got.Move.From.String(), got.Move.To.String(), got.Weight, w.from, w.to, w.weight)
		}
	}

	if moves := pb.LookupMove(hash+1, b); len(moves) != 0 {
		t.Errorf("unknown hash: got %v, want no moves", moves)
	}
}
