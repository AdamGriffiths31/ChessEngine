package book

import (
	"log/slog"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
)

// Prober loads one Polyglot book lazily and applies the opening-phase
// move-number gate.
//
// A Prober is constructed once per book file and reused across moves: the
// book is loaded from disk at most once (on the first Probe call within the
// opening phase), and a load failure is logged once and never retried.
type Prober struct {
	file      string
	book      *PolyglotBook
	attempted bool
}

// NewProber creates a Prober for one Polyglot file, or for the embedded
// book when file is Builtin. The file is not read
// until the first Probe call that falls within the opening phase (see
// BookMoveLimit); an empty path never attempts to load anything and Probe
// always reports a miss.
func NewProber(file string) *Prober {
	return &Prober{file: file}
}

// Probe looks up a book move for the given position. It returns (move, true)
// on a hit. It returns (nil, false) when: no book file was configured, the
// position's full-move number is past BookMoveLimit, the book failed to
// load, or the position simply is not in the book - all of these are
// ordinary "no book move, fall back to search" outcomes for the caller.
func (p *Prober) Probe(b *board.Board) (*board.Move, bool) {
	if p.file == "" {
		return nil, false
	}
	if b.GetFullMoveNumber() > BookMoveLimit {
		return nil, false
	}

	p.ensureLoaded()
	if p.book == nil {
		return nil, false
	}

	moves, err := p.book.LookupMove(GetPolyglotHash().HashPosition(b), b)
	if err != nil {
		return nil, false
	}

	best := moves[0]
	for _, move := range moves[1:] {
		if move.Weight > best.Weight {
			best = move
		}
	}
	return &best.Move, true
}

func (p *Prober) ensureLoaded() {
	if p.attempted {
		return
	}
	p.attempted = true

	pb, err := openBook(p.file)
	if err != nil {
		slog.Warn("failed to load opening book", "file", p.file, "error", err)
		return
	}
	p.book = pb
}
