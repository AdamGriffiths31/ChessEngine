package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/AdamGriffiths31/ChessEngine/internal/bench"
)

func parseEngineOptions(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func runSPRT(args []string) error {
	rootPath, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to resolve working directory: %w", err)
	}
	cfg := bench.DefaultSPRTConfig(rootPath)

	fs := flag.NewFlagSet("bench sprt", flag.ExitOnError)
	fs.StringVar(&cfg.BasePath, "base", "", "path to the baseline UCI binary (required)")
	fs.StringVar(&cfg.DevPath, "dev", "", "path to the candidate UCI binary (required)")
	fs.Float64Var(&cfg.Elo0, "elo0", cfg.Elo0, "SPRT elo0 bound (normalized Elo)")
	fs.Float64Var(&cfg.Elo1, "elo1", cfg.Elo1, "SPRT elo1 bound (normalized Elo)")
	fs.Float64Var(&cfg.Alpha, "alpha", cfg.Alpha, "SPRT alpha (type I error)")
	fs.Float64Var(&cfg.Beta, "beta", cfg.Beta, "SPRT beta (type II error)")
	fs.StringVar(&cfg.TimeControl, "tc", cfg.TimeControl, "fastchess time control, seconds+increment")
	fs.StringVar(&cfg.OpeningsFile, "openings", cfg.OpeningsFile, "EPD opening book path")
	fs.IntVar(&cfg.Concurrency, "concurrency", cfg.Concurrency, "concurrent games")
	fs.IntVar(&cfg.MaxGames, "games", cfg.MaxGames, "safety cap on total games")
	baseOptions := fs.String("base-options", "", `comma-separated UCI options for -base, e.g. "Hash=64"`)
	devOptions := fs.String("dev-options", "", `comma-separated UCI options for -dev, e.g. "Hash=64"`)
	fs.StringVar(&cfg.PGNFile, "pgn", "", "file to save the games to, in UCI notation")
	_ = fs.Parse(args)

	if cfg.BasePath == "" || cfg.DevPath == "" {
		fs.Usage()
		return fmt.Errorf("both -base and -dev are required")
	}

	cfg.BaseOptions = parseEngineOptions(*baseOptions)
	cfg.DevOptions = parseEngineOptions(*devOptions)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	result, err := bench.RunSPRT(ctx, cfg)
	if result == nil {
		return err
	}

	logger := bench.NewSPRTResultsLogger(rootPath)
	if logErr := logger.LogResult(result); logErr != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to log SPRT result: %v\n", logErr)
	}

	fmt.Printf("\nSPRT verdict: %s (llr=%.2f, bounds=[%.2f, %.2f], W-L-D=%d-%d-%d, games=%d)\n",
		result.Verdict, result.LLR, result.LBound, result.UBound,
		result.Wins, result.Losses, result.Draws, result.GamesTotal)

	return err
}
