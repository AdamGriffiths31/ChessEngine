package uci

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/game"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

func TestEngine_EndToEndProtocolSession(t *testing.T) {
	const badBookPath = "/nonexistent/definitely-not-a-real-book/path.bin"
	s := startPonderSession(t, NewUCIEngine())
	s.send("uci",
		"isready",
		"setoption name BookFile value "+badBookPath,
		"position startpos moves e2e4",
		"go depth 4")
	s.quit()

	var lines []string
	for line := range s.lines {
		lines = append(lines, line)
	}

	assertResponseOrder(t, lines)
	assertBestMoveIsLegalAfterE2E4(t, lines)
}

func TestThreadsOptionStartsHelpers(t *testing.T) {
	t.Parallel()
	engine := NewUCIEngine()
	engine.output = io.Discard
	if got := engine.handleCommand(ParseCommand("uci")); !strings.Contains(got, "option name Threads type spin default 1 ") {
		t.Errorf("uci does not offer Threads:\n%s", got)
	}
	engine.handleCommand(ParseCommand("setoption name BookFile value <empty>"))
	config := search.Config{MaxDepth: 10}
	if got := engine.searchWithFallback(t.Context(), config, movegen.White).Stats.HelperNodes; got != 0 {
		t.Errorf("default search used helpers: %d nodes", got)
	}
	engine.handleCommand(ParseCommand("setoption name Threads value 2"))
	engine.handleCommand(ParseCommand("ucinewgame"))
	if got := engine.searchWithFallback(t.Context(), config, movegen.White).Stats.HelperNodes; got == 0 {
		t.Error("Threads 2 searched no helper nodes")
	}
}

func assertResponseOrder(t *testing.T, lines []string) {
	t.Helper()

	var (
		idNameIdx    = -1
		idAuthorIdx  = -1
		uciokIdx     = -1
		readyokIdx   = -1
		firstInfoIdx = -1
		bestmoveIdx  = -1
	)

	for i, line := range lines {
		switch {
		case line == "id name ChessEngine":
			idNameIdx = i
		case line == "id author Adam Griffiths":
			idAuthorIdx = i
		case line == "uciok":
			uciokIdx = i
		case line == "readyok":
			readyokIdx = i
		case strings.HasPrefix(line, "info depth") && firstInfoIdx == -1:
			firstInfoIdx = i
		case strings.HasPrefix(line, "bestmove"):
			bestmoveIdx = i
		}
	}

	if idNameIdx == -1 || idAuthorIdx == -1 || uciokIdx == -1 {
		t.Fatalf("missing id/uciok lines in output:\n%s", strings.Join(lines, "\n"))
	}
	if idNameIdx >= uciokIdx || idAuthorIdx >= uciokIdx {
		t.Errorf("id lines must precede uciok: id name=%d id author=%d uciok=%d", idNameIdx, idAuthorIdx, uciokIdx)
	}

	if readyokIdx == -1 {
		t.Fatalf("missing readyok line in output:\n%s", strings.Join(lines, "\n"))
	}
	if readyokIdx <= uciokIdx {
		t.Errorf("readyok (line %d) must come after uciok (line %d)", readyokIdx, uciokIdx)
	}

	if firstInfoIdx == -1 {
		t.Fatalf("no 'info depth ...' line found in output:\n%s", strings.Join(lines, "\n"))
	}
	if bestmoveIdx == -1 {
		t.Fatalf("no 'bestmove ...' line found in output:\n%s", strings.Join(lines, "\n"))
	}
	if firstInfoIdx >= bestmoveIdx {
		t.Errorf("info line (line %d) must precede bestmove (line %d)", firstInfoIdx, bestmoveIdx)
	}
	if bestmoveIdx != len(lines)-1 {
		t.Errorf("bestmove must be the last line of output; got it at line %d of %d:\n%s",
			bestmoveIdx, len(lines)-1, strings.Join(lines, "\n"))
	}
}

func assertBestMoveIsLegalAfterE2E4(t *testing.T, lines []string) {
	t.Helper()

	last := lines[len(lines)-1]
	fields := strings.Fields(last)
	if len(fields) < 2 || fields[0] != "bestmove" {
		t.Fatalf("last line is not a well-formed bestmove line: %q", last)
	}
	bestMoveUCI := fields[1]

	gameEngine := game.NewEngine()
	e2e4, err := FromUCI("e2e4", gameEngine.GetState().Board)
	if err != nil {
		t.Fatalf("converting e2e4 failed: %v", err)
	}
	if err := gameEngine.MakeMove(e2e4); err != nil {
		t.Fatalf("making e2e4 failed: %v", err)
	}

	player := gameEngine.GetCurrentPlayer()
	legalMoves := movegen.GenerateAllMoves(gameEngine.GetState().Board, player)
	defer movegen.ReleaseMoveList(legalMoves)

	legalUCI := make([]string, legalMoves.Count)
	for i := range legalUCI {
		legalUCI[i] = legalMoves.Moves[i].UCI()
	}
	if !slices.Contains(legalUCI, bestMoveUCI) {
		t.Errorf("bestmove %q is not legal after 1.e4; legal moves: %s", bestMoveUCI, strings.Join(legalUCI, " "))
	}
}
