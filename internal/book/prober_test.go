package book

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestProberProbe(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		fen     string
		wantHit bool
	}{
		{"opening move found", defaultBin, board.StartFEN, true},
		{"builtin book", Builtin, board.StartFEN, true},
		{"past the move limit", defaultBin, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 11", false},
		{"position not in the book", defaultBin, "8/8/8/4k3/8/8/4K3/8 w - - 0 1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := testutil.MustFromFEN(t, tt.fen)

			move, ok := NewProber(tt.file).Probe(b)
			if ok != tt.wantHit {
				t.Fatalf("Probe hit = %v, want %v (move %+v)", ok, tt.wantHit, move)
			}
		})
	}
}

func TestProberLoadFailureIsGracefulAndCached(t *testing.T) {
	p := NewProber("testdata/does-not-exist.bin")
	b := testutil.MustFromFEN(t, board.StartFEN)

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
