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
	engine.handleCommand(ParseCommand("setoption name Hash value 64"))
	if got, want := engine.searchEngine.TranspositionTableEntries(), hashEntries(64); got != want {
		t.Fatalf("after Hash 64, table entries = %d, want %d", got, want)
	}
}
