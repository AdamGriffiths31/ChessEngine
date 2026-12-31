package bench

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildSPRTArgs(t *testing.T) {
	cfg := SPRTConfig{
		BasePath:     "/bin/base-uci",
		DevPath:      "/bin/dev-uci",
		Elo0:         0,
		Elo1:         5,
		Alpha:        0.05,
		Beta:         0.05,
		TimeControl:  "10+0.1",
		OpeningsFile: "/data/openings.epd",
		Concurrency:  1,
		MaxGames:     4000,
	}

	got := BuildSPRTArgs(cfg)
	want := []string{
		"-engine", "cmd=/bin/dev-uci", "name=Dev", "dir=" + filepath.Dir("/bin/dev-uci"),
		"-engine", "cmd=/bin/base-uci", "name=Base", "dir=" + filepath.Dir("/bin/base-uci"),
		"-each", "proto=uci", "tc=10+0.1", "option.BookFile=<empty>",
		"-rounds", "2000",
		"-games", "2",
		"-repeat",
		"-openings", "file=/data/openings.epd", "format=epd", "order=random",
		"-concurrency", "1",
		"-sprt", "elo0=0", "elo1=5", "alpha=0.05", "beta=0.05", "model=normalized",
		"-maxmoves", "200",
		"-recover",
		"-draw", "movenumber=40", "movecount=8", "score=10",
		"-resign", "movecount=6", "score=800",
		"-autosaveinterval", "0",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("BuildSPRTArgs mismatch:\n got:  %v\n want: %v", got, want)
	}
}

func TestBuildSPRTArgsWithPGNFile(t *testing.T) {
	got := BuildSPRTArgs(SPRTConfig{PGNFile: "/tmp/games.pgn"})
	want := []string{"-pgnout", "file=/tmp/games.pgn", "notation=uci"}

	if tail := got[len(got)-len(want):]; !reflect.DeepEqual(tail, want) {
		t.Errorf("BuildSPRTArgs tail = %v, want %v", tail, want)
	}
}

func TestBuildSPRTArgsWithEngineOptions(t *testing.T) {
	got := BuildSPRTArgs(SPRTConfig{
		DevPath:     "/bin/dev-uci",
		BasePath:    "/bin/base-uci",
		DevOptions:  []string{"Hash=64", "UseNNUE=false"},
		BaseOptions: []string{"Hash=32"},
	})
	want := []string{
		"-engine", "cmd=/bin/dev-uci", "name=Dev", "dir=" + filepath.Dir("/bin/dev-uci"), "option.Hash=64", "option.UseNNUE=false",
		"-engine", "cmd=/bin/base-uci", "name=Base", "dir=" + filepath.Dir("/bin/base-uci"), "option.Hash=32",
		"-each",
	}

	if head := got[:len(want)]; !reflect.DeepEqual(head, want) {
		t.Errorf("BuildSPRTArgs head = %v, want %v", head, want)
	}
}
