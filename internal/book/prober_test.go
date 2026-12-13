package book

import (
	"os"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

func TestProberProbe(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		fen     string
		wantHit bool
	}{
		{"no book file", "", startFEN, false},
		{"opening move found", performanceBin, startFEN, true},
		{"builtin book", Builtin, startFEN, true},
		{"past the move limit", performanceBin, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 11", false},
		{"position not in the book", performanceBin, "8/8/8/4k3/8/8/4K3/8 w - - 0 1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.file != "" && tt.file != Builtin {
				if _, err := os.Stat(tt.file); os.IsNotExist(err) {
					t.Skipf("%s not found", tt.file)
				}
			}
			b, err := board.FromFEN(tt.fen)
			if err != nil {
				t.Fatal(err)
			}

			move, ok := NewProber(tt.file).Probe(b)
			if ok != tt.wantHit {
				t.Fatalf("Probe hit = %v, want %v (move %+v)", ok, tt.wantHit, move)
			}
			if ok && move == nil {
				t.Error("Probe reported a hit but returned a nil move")
			}
		})
	}
}

func TestProberLoadFailureIsGracefulAndCached(t *testing.T) {
	p := NewProber("testdata/does-not-exist.bin")
	b, err := board.FromFEN(startFEN)
	if err != nil {
		t.Fatal(err)
	}

	for range 3 {
		if move, ok := p.Probe(b); ok {
			t.Errorf("Probe hit with an unloadable book: %+v", move)
		}
	}
	if p.book != nil {
		t.Error("book should stay nil after a failed load")
	}
	if !p.attempted {
		t.Error("attempted should be set after the first load")
	}
}
