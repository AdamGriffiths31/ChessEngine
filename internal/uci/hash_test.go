package uci

import (
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

func hashEntries(sizeMB int) int {
	engine := search.NewMinimaxEngine()
	engine.SetTranspositionTableSize(sizeMB)
	return engine.TranspositionTableEntries()
}

func TestUCIHash_DefaultIs128MB(t *testing.T) {
	engine := NewUCIEngine()
	if got, want := engine.searchEngine.TranspositionTableEntries(), hashEntries(128); got != want {
		t.Fatalf("new engine table entries = %d, want %d for 128MB", got, want)
	}
}

func TestUCIHash_SetOptionChangesSize(t *testing.T) {
	engine := NewUCIEngine()
	engine.HandleCommand("setoption name Hash value 64")
	if got, want := engine.searchEngine.TranspositionTableEntries(), hashEntries(64); got != want {
		t.Fatalf("after Hash 64, table entries = %d, want %d", got, want)
	}
}

func TestUCIHash_NewGameAppliesDefault(t *testing.T) {
	engine := NewUCIEngine()
	engine.searchEngine.SetTranspositionTableSize(256)
	engine.HandleCommand("ucinewgame")
	if got, want := engine.searchEngine.TranspositionTableEntries(), hashEntries(128); got != want {
		t.Fatalf("ucinewgame table entries = %d, want %d for default 128MB", got, want)
	}
}

func TestUCIHash_NewGameAppliesSetOption(t *testing.T) {
	engine := NewUCIEngine()
	engine.HandleCommand("setoption name Hash value 64")
	engine.searchEngine.SetTranspositionTableSize(256)
	engine.HandleCommand("ucinewgame")
	if got, want := engine.searchEngine.TranspositionTableEntries(), hashEntries(64); got != want {
		t.Fatalf("ucinewgame table entries = %d, want %d for Hash 64", got, want)
	}
}
