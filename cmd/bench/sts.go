package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/bench"
	"github.com/AdamGriffiths31/ChessEngine/internal/epd"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

const (
	defaultSTSFile = "testdata/STS2.epd"

	stsHistoryHeader = `# STS Benchmark Results History

This file tracks the STS (Strategic Test Suite) performance of ChessEngine over time.

## Results Summary

| Date | Commit | EPD File | Positions | Score | Max | Percent | STS Rating | Correct | Depth | Timeout | Avg Time | Total Time | NPS | Avg Depth | Notes |
|------|--------|----------|-----------|-------|-----|---------|------------|---------|-------|---------|----------|------------|-----|-----------|-------|
`
)

func runSTS(args []string) error {
	fs := flag.NewFlagSet("bench sts", flag.ExitOnError)
	fs.Usage = func() {
		out := fs.Output()
		_, _ = fmt.Fprintf(out, "Usage: bench sts [flags] [epd-file-or-glob...]\n\n")
		_, _ = fmt.Fprintf(out, "Paths may be files or globs. With no paths, %s is used.\n", defaultSTSFile)
		_, _ = fmt.Fprintf(out, "Standard run: bench sts -depth 999 -timeout 5 -max 10 -history tools/results/sts_history.md testdata/STS*.epd\n\n")
		fs.PrintDefaults()
	}
	depth := fs.Int("depth", 5, "Search depth for each position")
	timeout := fs.Int("timeout", 5, "Timeout per position in seconds")
	maxPositions := fs.Int("max", 0, "Maximum number of positions to test per file (0 = all)")
	verbose := fs.Bool("verbose", false, "Show detailed results for each position")
	ttSize := fs.Int("ttsize", 256, "Transposition table size in MB")
	clearTT := fs.Bool("clear-tt", true, "Clear transposition table between positions (recommended for EPD benchmarks)")
	history := fs.String("history", "", "Append one row to this markdown file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	files, err := resolveEPDFiles(fs.Args())
	if err != nil {
		return err
	}

	fmt.Printf("STS (Strategic Test Suite) Benchmark\n")
	fmt.Printf("====================================\n")
	fmt.Printf("Search Depth: %d\n", *depth)
	fmt.Printf("Timeout per position: %d seconds\n", *timeout)
	fmt.Printf("Transposition Table: %d MB\n", *ttSize)
	fmt.Printf("Clear TT between positions: %v\n", *clearTT)
	if *maxPositions > 0 {
		fmt.Printf("Max positions per file: %d\n", *maxPositions)
	}
	fmt.Printf("Verbose output: %v\n", *verbose)
	if *history != "" {
		fmt.Printf("History file: %s\n", *history)
	}
	fmt.Printf("\nEPD files (%d):\n", len(files))
	for _, file := range files {
		fmt.Printf("  %s\n", file)
	}
	fmt.Println()

	engine := search.NewMinimaxEngine()
	if *ttSize > 0 {
		engine.SetTranspositionTableSize(*ttSize)
		fmt.Printf("Initialized transposition table: %d MB\n", *ttSize)
	}

	searchConfig := search.Config{
		MaxDepth: *depth,
		MaxTime:  time.Duration(*timeout) * time.Second,
	}
	scorer := epd.NewSTSScorerWithTTClear(engine, searchConfig, false, *clearTT)

	fmt.Printf("\nRunning STS benchmark...\n")
	fmt.Printf("------------------------\n")

	startTime := time.Now()
	var allResults []epd.STSResult
	totalScore := 0
	maxScore := 0
	for _, file := range files {
		fmt.Printf("Processing %s...\n", filepath.Base(file))
		positions, err := loadEPDPositions(file, *maxPositions)
		if err != nil {
			return err
		}
		suite := scorer.ScoreSuite(context.Background(), positions, filepath.Base(file), nil)
		allResults = append(allResults, suite.Results...)
		totalScore += suite.TotalScore
		maxScore += suite.MaxScore
	}
	totalTime := time.Since(startTime)
	if len(allResults) == 0 {
		return fmt.Errorf("no positions to test")
	}

	scorePercent := float64(totalScore) / float64(maxScore) * 100.0
	combined := epd.STSSuiteResult{
		SuiteName:     stsFileDescription(files),
		Results:       allResults,
		TotalScore:    totalScore,
		MaxScore:      maxScore,
		ScorePercent:  scorePercent,
		PositionCount: len(allResults),
	}
	displayResults(combined, *verbose, totalTime)

	if *history == "" {
		return nil
	}

	rootPath, err := os.Getwd()
	if err != nil {
		rootPath = "."
	}
	agg := bench.ComputeSTSAggregates(allResults, totalTime)
	avgTime := totalTime / time.Duration(len(allResults))
	summary := bench.STSSummaryRecord{
		Timestamp:       time.Now().Format("2006-01-02 15:04"),
		GitCommit:       bench.GitCommit(rootPath),
		FileDescription: stsFileDescription(files),
		PositionCount:   len(allResults),
		TotalScore:      totalScore,
		MaxScore:        maxScore,
		ScorePercent:    scorePercent,
		CorrectMoves:    agg.CorrectMoves,
		STSRating:       bench.CalculateSTSRating(scorePercent),
		Depth:           *depth,
		TimeoutSeconds:  *timeout,
		AvgTimeMS:       avgTime.Milliseconds(),
		TotalTimeMS:     totalTime.Milliseconds(),
		NodesPerSecond:  agg.NodesPerSec,
		AverageDepth:    agg.AvgDepth,
		Notes:           stsNotes(*depth, *timeout, *maxPositions, len(files)),
	}
	if err := appendSTSHistory(*history, bench.FormatSTSHistoryRow(summary)); err != nil {
		return err
	}
	fmt.Printf("\nResults appended to %s\n", *history)
	return nil
}

func resolveEPDFiles(args []string) ([]string, error) {
	if len(args) == 0 {
		args = []string{defaultSTSFile}
	}
	var files []string
	for _, arg := range args {
		if strings.ContainsAny(arg, "*?[") {
			matches, err := filepath.Glob(arg)
			if err != nil {
				return nil, fmt.Errorf("invalid EPD glob %s: %w", arg, err)
			}
			if len(matches) == 0 {
				return nil, fmt.Errorf("no EPD files matched %s", arg)
			}
			sort.Strings(matches)
			files = append(files, matches...)
			continue
		}
		files = append(files, arg)
	}
	return files, nil
}

func loadEPDPositions(path string, maxPositions int) ([]*epd.Position, error) {
	content, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("failed to read EPD file %s: %w", path, err)
	}
	positions, err := epd.ParseEPDFile(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse EPD file %s: %w", path, err)
	}
	if maxPositions > 0 && maxPositions < len(positions) {
		positions = positions[:maxPositions]
	}
	fmt.Printf("  %d positions\n", len(positions))
	return positions, nil
}

func stsFileDescription(files []string) string {
	if len(files) == 1 {
		return filepath.Base(files[0])
	}
	return fmt.Sprintf("STS1-%d (%d files)", len(files), len(files))
}

func stsNotes(depth, timeout, maxPositions, fileCount int) string {
	if fileCount > 1 && maxPositions > 0 {
		return fmt.Sprintf("depth=%d, timeout=%ds, %d per file, %d files", depth, timeout, maxPositions, fileCount)
	}
	if fileCount > 1 {
		return fmt.Sprintf("depth=%d, timeout=%ds, all positions, %d files", depth, timeout, fileCount)
	}
	if maxPositions > 0 {
		return fmt.Sprintf("depth=%d, timeout=%ds, max=%d", depth, timeout, maxPositions)
	}
	return fmt.Sprintf("depth=%d, timeout=%ds", depth, timeout)
}

func appendSTSHistory(path, row string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return fmt.Errorf("failed to create results directory: %w", err)
	}
	cleaned := filepath.Clean(path)
	if _, err := os.Stat(cleaned); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(cleaned, []byte(stsHistoryHeader), 0600); err != nil {
			return fmt.Errorf("failed to create history file: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("failed to stat history file: %w", err)
	}
	f, err := os.OpenFile(cleaned, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open history file: %w", err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(row + "\n"); err != nil {
		return fmt.Errorf("failed to append history row: %w", err)
	}
	return nil
}

func displayResults(results epd.STSSuiteResult, verbose bool, totalTime time.Duration) {
	fmt.Printf("\nSTS Benchmark Results\n")
	fmt.Printf("=====================\n")
	fmt.Printf("Suite: %s\n", results.SuiteName)
	fmt.Printf("Positions tested: %d\n", results.PositionCount)
	fmt.Printf("Total score: %d/%d (%.1f%%)\n",
		results.TotalScore, results.MaxScore, results.ScorePercent)
	fmt.Printf("Total time: %v\n", totalTime)
	fmt.Printf("Average time per position: %v\n", totalTime/time.Duration(results.PositionCount))

	stsRating := bench.CalculateSTSRating(results.ScorePercent)
	fmt.Printf("Approximate STS Rating: %d\n", stsRating)

	bench.ShowPerformanceCategory(stsRating)

	if verbose {
		fmt.Printf("\nDetailed Position Results:\n")
		fmt.Printf("--------------------------\n")
		fmt.Printf("%-4s %-10s %-10s %-6s %-8s %-8s %-6s %s\n",
			"#", "Best Move", "Engine", "Score", "Time", "Nodes", "Depth", "Comment")
		fmt.Printf("-------------------------------------------------------------------------------------------\n")

		for i, result := range results.Results {
			display := ""
			if result.Position.ID != "" {
				display = result.Position.ID
			}
			if result.Position.Comment != "" {
				if display != "" {
					display += " | " + result.Position.Comment
				} else {
					display = result.Position.Comment
				}
			}

			if display != "" {
				display += " | FEN: " + result.Position.Board.ToFEN()
			} else {
				display = "FEN: " + result.Position.Board.ToFEN()
			}

			nodesStr := bench.FormatNodeCount(float64(result.Result.Stats.NodesSearched))

			fmt.Printf("%-4d %-10s %-10s %-6d %-8v %-8s %-6d %s\n",
				i+1,
				result.Position.BestMove,
				result.EngineMoveStr,
				result.Score,
				result.TestDuration.Round(time.Millisecond),
				nodesStr,
				result.Result.Stats.Depth,
				display)
		}
	}

	fmt.Printf("\nSummary Statistics:\n")
	fmt.Printf("-------------------\n")
	agg := bench.ComputeSTSAggregates(results.Results, totalTime)
	fmt.Printf("Correct moves (10 points): %d/%d (%.1f%%)\n",
		agg.CorrectMoves, results.PositionCount,
		float64(agg.CorrectMoves)/float64(results.PositionCount)*100.0)

	partialCredit := results.TotalScore - (agg.CorrectMoves * 10)
	fmt.Printf("Partial credit points: %d\n", partialCredit)

	avgScore := float64(results.TotalScore) / float64(results.PositionCount)
	fmt.Printf("Average score per position: %.2f/10\n", avgScore)

	fmt.Printf("Average depth: %.1f\n", agg.AvgDepth)
	fmt.Printf("Total nodes: %s\n", bench.FormatNodeCount(float64(agg.TotalNodes)))
	fmt.Printf("Nodes per second: %s\n", bench.FormatNodeCount(agg.NodesPerSec))
}
