package uci

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/book"
	"github.com/AdamGriffiths31/ChessEngine/internal/game"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/nnue"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

const (
	// DefaultMaxDepth is the depth used when go does not set one.
	DefaultMaxDepth = 999
	// DefaultMoveTime is the time used when go sets neither movetime nor a clock.
	DefaultMoveTime = 5 * time.Second

	defaultHashMB    = 128
	emptyOptionValue = "<empty>"
)

// Engine is the UCI front end.
type Engine struct {
	engine           *game.Engine
	searchEngine     *search.MinimaxEngine
	options          map[string]string
	cancelSearch     context.CancelFunc
	searchDone       chan struct{}
	ponder           *ponderState
	ponderTimer      *time.Timer
	outputMu         sync.Mutex
	output           io.Writer
	moveNumber       int
	session          string
	gameNumber       int
	prevMoveFromBook bool
	uciLogEnabled    bool
	bookFile         string
	prober           *book.Prober
}

// NewUCIEngine returns an engine on the starting position, using the built-in book.
func NewUCIEngine() *Engine {
	searchEngine := search.NewMinimaxEngine()
	searchEngine.SetTranspositionTableSize(defaultHashMB)

	return &Engine{
		engine:        game.NewEngine(),
		searchEngine:  searchEngine,
		options:       make(map[string]string),
		session:       fmt.Sprintf("%d-%d", time.Now().Unix(), os.Getpid()),
		uciLogEnabled: slog.Default().Enabled(context.Background(), slog.LevelDebug),
		bookFile:      book.Builtin,
	}
}

// SetBookFile selects the opening book. An empty path turns the book off.
func (ue *Engine) SetBookFile(path string) {
	ue.bookFile = path
	ue.prober = nil
	if path != "" {
		slog.Info("book file set", "path", path)
	} else {
		slog.Info("no book file configured")
	}
}

// Run reads UCI commands until quit.
func (ue *Engine) Run(input io.Reader, output io.Writer) error {
	if input == nil || output == nil {
		return fmt.Errorf("input and output cannot be nil")
	}

	ue.output = output

	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		line := scanner.Text()

		if ue.uciLogEnabled {
			slog.Debug("uci", "dir", "in", "line", line)
		}

		cmd := ParseCommand(line)
		switch cmd.Name {
		case "go":
			ue.startSearch(cmd.Args)
			continue
		case "ponderhit":
			ue.handlePonderHit()
			continue
		case "quit":
			ue.handleStop()
			ue.waitForSearch()
			return scanner.Err()
		case "position", "setoption", "ucinewgame", "bench":
			ue.waitForSearch()
		}

		if response := ue.handleCommand(cmd); response != "" {
			ue.send(response)
		}
	}

	ue.waitForSearch()
	return scanner.Err()
}

func (ue *Engine) startSearch(args []string) {
	ue.waitForSearch()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	ue.cancelSearch = cancel
	ue.searchDone = done

	params := ParseGo(args)
	player := ue.engine.GetCurrentPlayer()
	budget := ue.searchTimeout(params, player)
	if params.Ponder {
		ue.ponder = &ponderState{cancel: cancel, hitLimit: budget.Soft}
	}

	go func() {
		defer close(done)
		defer cancel()
		ue.handleGo(ctx, params, player, budget)
	}()
}

func (ue *Engine) waitForSearch() {
	if ue.searchDone != nil {
		if ue.ponder != nil {
			ue.ponder.cancelUnlessHit()
		}
		<-ue.searchDone
		ue.searchDone = nil
		ue.cancelSearch = nil
		ue.ponder = nil
		if ue.ponderTimer != nil {
			ue.ponderTimer.Stop()
			ue.ponderTimer = nil
		}
	}
}

func (ue *Engine) send(line string) {
	if ue.uciLogEnabled {
		slog.Debug("uci", "dir", "out", "line", line)
	}
	ue.outputMu.Lock()
	defer ue.outputMu.Unlock()
	if _, err := fmt.Fprintln(ue.output, line); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

// HandleCommand runs one UCI command and returns its response.
func (ue *Engine) HandleCommand(input string) string {
	return ue.handleCommand(ParseCommand(input))
}

func (ue *Engine) handleCommand(cmd Command) string {
	switch cmd.Name {
	case "uci":
		return ue.handleUCI()
	case "isready":
		return "readyok"
	case "position":
		return ue.handlePosition(cmd.Args)
	case "stop":
		return ue.handleStop()
	case "setoption":
		return ue.handleSetOption(cmd.Args)
	case "ucinewgame":
		return ue.handleNewGame()
	case "bench":
		return ue.handleBench(cmd.Args)
	}
	return ""
}

func (ue *Engine) handleBench(args []string) string {
	report, err := BenchReport(args)
	if err != nil {
		slog.Error("bench failed", "error", err)
		return ""
	}
	return report
}

// BenchReport formats a fixed-depth search of the bench positions.
func BenchReport(args []string) (string, error) {
	depth := search.DefaultBenchDepth
	if len(args) > 0 {
		if _, err := fmt.Sscanf(args[0], "%d", &depth); err != nil || depth < 1 {
			return "", fmt.Errorf("invalid bench depth %q", args[0])
		}
	}
	result, err := search.RunBench(depth)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Depth: %d\nPositions: %d\nTime (ms): %d\nBench: %d nodes %d nps",
		depth, len(search.BenchFENs), result.Elapsed.Milliseconds(), result.Nodes, result.NodesPerSecond()), nil
}

func (ue *Engine) handleUCI() string {
	response := []string{
		"id name ChessEngine",
		"id author Adam Griffiths",
		fmt.Sprintf("option name Hash type spin default %d min 1 max 1024", defaultHashMB),
		fmt.Sprintf("option name Threads type spin default 1 min 1 max %d", search.MaxThreads),
		"option name Move Overhead type spin default 50 min 0 max 5000",
		"option name Ponder type check default false",
		"option name BookFile type string default " + book.Builtin,
		"option name EvalFile type string default " + emptyOptionValue,
		"uciok",
	}

	return strings.Join(response, "\n")
}

func (ue *Engine) handlePosition(args []string) string {
	fen, moveList, err := ParsePosition(args)
	if err != nil {
		slog.Error("position: parse failed", "fen", fen, "error", err)
		return ""
	}

	if err := ue.engine.LoadFromFEN(fen); err != nil {
		slog.Error("position: FEN load failed", "fen", fen, "error", err)
		return ""
	}

	for _, moveStr := range moveList {
		move, err := FromUCI(moveStr, ue.engine.GetState().Board)
		if err != nil {
			slog.Error("position: move conversion failed", "move", moveStr, "error", err)
			return ""
		}

		err = ue.engine.MakeMove(move)
		if err != nil {
			slog.Error("position: make move failed", "move", moveStr, "error", err)
			return ""
		}
	}

	return ""
}

func (ue *Engine) handleGo(ctx context.Context, params SearchParams, player movegen.Player, budget timeBudget) {
	config := ue.buildSearchConfig(params)
	config.MaxTime = budget.Hard
	config.SoftTime = budget.Soft

	ponder := ue.ponder
	if ponder != nil {
		config.MaxTime = 0
		config.SoftElapsed = ponder.softElapsed
	}

	ue.moveNumber++

	searchFEN := ue.engine.GetCurrentFEN()
	searchStart := time.Now()
	prevMoveFromBook := ue.prevMoveFromBook
	result, bookOutcome := ue.runSearch(ctx, config, player)
	if ponder != nil {
		if ponder.markReadyAndCheckHeld() {
			<-ctx.Done()
		}
		if !ponder.wasHit() {
			ue.prevMoveFromBook = prevMoveFromBook
		}
	}
	searchDuration := time.Since(searchStart)

	bestMoveUCI := result.BestMove.UCI()

	pvString := ""
	if len(result.Stats.PrincipalVariation) > 0 {
		pvMoves := make([]string, len(result.Stats.PrincipalVariation))
		for i, move := range result.Stats.PrincipalVariation {
			pvMoves[i] = move.UCI()
		}
		pvString = strings.Join(pvMoves, " ")
	}

	infoMessage := FormatInfo(result.Stats.Depth, int(result.Score), result.Stats.TotalNodes(), searchDuration, pvString)
	ue.send(infoMessage)

	formattedBestMove := FormatBestMove(bestMoveUCI, ue.ponderMove(result))

	ponderOutcome := ponder.outcome()

	ue.logMove(moveLog{
		fen:     searchFEN,
		player:  player,
		params:  params,
		budget:  budget.Hard,
		soft:    config.SoftTime,
		elapsed: searchDuration,
		move:    bestMoveUCI,
		result:  result,
		book:    bookOutcome,
		ponder:  ponderOutcome,
	})

	if ponderOutcome == PonderMiss {
		ue.moveNumber--
	}

	if ue.moveNumber%10 == 0 {
		ttStats := ue.searchEngine.TTStats()
		if ttStats.Hits > 0 || ttStats.Misses > 0 {
			ue.send(fmt.Sprintf("info string TT: %d hits, %d misses, %d collisions, %.1f%% hit rate | Second bucket: %d uses, %.1f%% rate",
				ttStats.Hits, ttStats.Misses, ttStats.Collisions, ttStats.HitRate, ttStats.SecondBucketUse, ttStats.SecondBucketRate))
		}
	}

	ue.send(formattedBestMove)
}

func (ue *Engine) buildSearchConfig(params SearchParams) search.Config {
	config := search.Config{
		MaxDepth:          DefaultMaxDepth,
		RepetitionHistory: ue.engine.HashHistory(),
	}

	if params.Depth > 0 {
		config.MaxDepth = params.Depth
	}
	if params.Nodes > 0 {
		config.MaxNodes = params.Nodes
	}

	return config
}

func (ue *Engine) searchTimeout(params SearchParams, player movegen.Player) timeBudget {
	overhead := ue.moveOverhead()
	budget := timeBudget{Hard: DefaultMoveTime}

	switch {
	case params.Infinite:
		budget.Hard = 24 * time.Hour
	case params.MoveTime > 0:
		budget.Hard = max(params.MoveTime-overhead, time.Millisecond)
	case params.WTime > 0 || params.BTime > 0:
		timeLeft, increment := params.WTime, params.WInc
		if player == movegen.Black {
			timeLeft, increment = params.BTime, params.BInc
		}
		budget = allocateTime(timeLeft, increment, params.MovesToGo, overhead)
	}

	return budget
}

func (ue *Engine) moveOverhead() time.Duration {
	var ms int
	if v, ok := ue.options["Move Overhead"]; ok {
		if _, err := fmt.Sscanf(v, "%d", &ms); err == nil && ms >= 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return DefaultMoveOverhead
}

func (ue *Engine) runSearch(ctx context.Context, config search.Config, player movegen.Player) (search.Result, bookOutcome) {
	bookMove, outcome := ue.probeBook()
	ue.prevMoveFromBook = outcome.Used
	if outcome.Used {
		return search.Result{
			BestMove: bookMove,
			Score:    0,
			Stats:    search.Stats{BookMoveUsed: true, StopReason: search.StopReasonBook},
		}, outcome
	}

	return ue.searchWithFallback(ctx, config, player), outcome
}

func (ue *Engine) searchWithFallback(ctx context.Context, config search.Config, player movegen.Player) (result search.Result) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("search panicked; playing fallback move",
				"move_number", ue.moveNumber, "panic", fmt.Sprint(r),
				"fen", ue.engine.GetCurrentFEN(), "player", player.String())
			result = ue.fallbackResult(player)
		}
	}()

	searchBoard, err := board.FromFEN(ue.engine.GetCurrentFEN())
	if err != nil {
		slog.Error("search board copy failed; playing fallback move", "error", err)
		return ue.fallbackResult(player)
	}

	return ue.searchEngine.FindBestMove(ctx, searchBoard, player, config)
}

func (ue *Engine) fallbackResult(player movegen.Player) search.Result {
	moves := movegen.GenerateAllMoves(ue.engine.GetState().Board, player)
	defer movegen.ReleaseMoveList(moves)

	if moves.Count > 0 {
		return search.Result{
			BestMove: moves.Moves[0],
			Score:    0,
			Stats:    search.Stats{},
		}
	}

	return search.Result{
		BestMove: board.Move{
			From: board.Square{File: -1, Rank: -1},
			To:   board.Square{File: -1, Rank: -1},
		},
		Score: 0,
		Stats: search.Stats{},
	}
}

func (ue *Engine) probeBook() (board.Move, bookOutcome) {
	if ue.bookFile == "" {
		return board.Move{}, bookOutcome{Reason: BookNotConfigured}
	}
	if ue.prober == nil {
		ue.prober = book.NewProber(ue.bookFile)
	}
	move, ok := ue.prober.Probe(ue.engine.GetState().Board)
	if !ok {
		if ue.prevMoveFromBook {
			return board.Move{}, bookOutcome{Reason: BookLeft}
		}
		return board.Move{}, bookOutcome{Reason: BookNoEntry}
	}
	return *move, bookOutcome{Used: true, Reason: BookHit}
}

func (ue *Engine) handleStop() string {
	if ue.cancelSearch != nil {
		ue.cancelSearch()
	}
	return ""
}

func (ue *Engine) handleSetOption(args []string) string {
	name, value, err := ParseSetOption(args)
	if err != nil {
		slog.Warn("invalid setoption", "args", args, "error", err)
		return ""
	}

	ue.options[name] = value

	switch name {
	case "Hash":
		var hashSizeMB int
		if _, err := fmt.Sscanf(value, "%d", &hashSizeMB); err == nil && hashSizeMB > 0 {
			ue.searchEngine.SetTranspositionTableSize(hashSizeMB)
		}
	case "Threads":
		var threads int
		if _, err := fmt.Sscanf(value, "%d", &threads); err == nil {
			ue.searchEngine.SetThreads(threads)
		}
	case "BookFile":
		if value == emptyOptionValue {
			value = ""
		}
		ue.SetBookFile(value)
	case "EvalFile":
		ue.setEvalFile(value)
	}

	return ""
}

func (ue *Engine) setEvalFile(path string) {
	if path == emptyOptionValue {
		path = ""
	}
	evaluator, err := nnue.EvaluatorFor(path)
	if err != nil {
		slog.Error("loading EvalFile failed; using the embedded network", "path", path, "error", err)
		evaluator = nnue.NewDefaultEvaluator()
	}
	ue.searchEngine.SetEvaluator(evaluator)
}

func (ue *Engine) hashSizeMB() int {
	hashSize := defaultHashMB
	if hashStr, exists := ue.options["Hash"]; exists {
		if _, err := fmt.Sscanf(hashStr, "%d", &hashSize); err != nil || hashSize < 1 {
			return defaultHashMB
		}
	}
	return hashSize
}

func (ue *Engine) handleNewGame() string {
	ue.engine.Reset()
	ue.moveNumber = 0
	ue.gameNumber++
	ue.prevMoveFromBook = false

	ue.searchEngine.ClearSearchState()

	hashSize := ue.hashSizeMB()
	ue.searchEngine.SetTranspositionTableSize(hashSize)

	slog.Info("new game", "session", ue.session, "game", ue.gameNumber, "hash_mb", hashSize)

	return ""
}
