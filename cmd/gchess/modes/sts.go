// Package modes runs the STS benchmark.
package modes

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/bench"
	"github.com/AdamGriffiths31/ChessEngine/internal/epd"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
	"github.com/AdamGriffiths31/ChessEngine/internal/ui"
)

// STSMode implements Strategic Test Suite benchmark functionality
type STSMode struct {
	prompter *ui.Prompter
	rootPath string
}

// STSConfig holds configuration for STS benchmark runs
type STSConfig struct {
	Depth        int
	Timeout      int
	MaxPositions int
	EPDDir       string
	ResultsFile  string
	Verbose      bool
}

// STSResults contains the results of an STS benchmark run
type STSResults struct {
	Files           []string
	TotalScore      int
	MaxScore        int
	PositionsTested int
	CorrectMoves    int
	TotalTime       time.Duration
	AverageDepth    float64
	NodesPerSecond  int64
	ScorePercent    float64
	STSRating       int
	GitCommit       string
	Config          STSConfig
	JSONLFile       string
	summary         bench.STSSummaryRecord
}

// NewSTSMode creates a new STS benchmark mode
func NewSTSMode() *STSMode {
	rootPath, err := os.Getwd()
	if err != nil {
		rootPath = "."
	}

	prompter := ui.NewPrompter()

	return &STSMode{
		prompter: prompter,
		rootPath: rootPath,
	}
}

// Run executes the STS benchmark mode
func (sm *STSMode) Run() error {
	fmt.Println("STS (Strategic Test Suite) Benchmark Runner with Results Recording")
	fmt.Println("==================================================================")
	fmt.Println("")

	config, err := sm.getSTSConfig()
	if err != nil {
		return fmt.Errorf("failed to get STS configuration: %w", err)
	}

	sm.showConfiguration(config)

	epdFiles, err := sm.findSTSFiles(config.EPDDir)
	if err != nil {
		return err
	}

	fmt.Printf("Found %d STS files:\n", len(epdFiles))
	for _, file := range epdFiles {
		fmt.Printf("  %s\n", filepath.Base(file))
	}
	totalPositions := config.MaxPositions * len(epdFiles)
	fmt.Printf("Total positions to test: %d (%d per file)\n", totalPositions, config.MaxPositions)
	fmt.Println("")

	proceed, err := sm.prompter.PromptForConfirmation("Proceed with STS benchmark?", true)
	if err != nil {
		return err
	}

	if !proceed {
		fmt.Println("STS benchmark cancelled.")
		return nil
	}

	results, err := sm.runSTSBenchmark(config, epdFiles)
	if err != nil {
		return err
	}

	sm.displayResults(results)

	if err := sm.saveResults(results); err != nil {
		fmt.Printf("Warning: Failed to save results: %v\n", err)
	} else {
		fmt.Printf("\nResults saved to %s\n", config.ResultsFile)
	}
	fmt.Printf("JSONL results: %s\n", results.JSONLFile)

	return nil
}

func (sm *STSMode) getSTSConfig() (STSConfig, error) {
	config := STSConfig{
		Depth:        999,
		Timeout:      5,
		MaxPositions: 10,
		EPDDir:       "testdata",
		ResultsFile:  "tools/results/sts_history.md",
		Verbose:      true,
	}

	timeout, err := sm.prompter.PromptForNumber("Enter timeout per position in seconds", 1, 3600)
	if err != nil {
		return config, err
	}
	config.Timeout = timeout

	maxPositions, err := sm.prompter.PromptForNumber("Enter max positions per file", 1, 1000)
	if err != nil {
		return config, err
	}
	config.MaxPositions = maxPositions

	verbose, err := sm.prompter.PromptForConfirmation("Enable verbose output?", true)
	if err != nil {
		return config, err
	}
	config.Verbose = verbose

	return config, nil
}

func (sm *STSMode) showConfiguration(config STSConfig) {
	fmt.Println("Configuration:")
	fmt.Printf("  Search Depth: %d\n", config.Depth)
	fmt.Printf("  Timeout: %ds per position\n", config.Timeout)
	fmt.Printf("  Max Positions: %d per file\n", config.MaxPositions)
	fmt.Printf("  EPD Directory: %s\n", config.EPDDir)
	fmt.Printf("  Results File: %s\n", config.ResultsFile)
	fmt.Printf("  Verbose: %v\n", config.Verbose)
	fmt.Println("")
}

func (sm *STSMode) findSTSFiles(epdDir string) ([]string, error) {
	if _, err := os.Stat(epdDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("EPD directory '%s' not found", epdDir)
	}

	pattern := filepath.Join(epdDir, "STS*.epd")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to find STS files: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no STS*.epd files found in '%s'", epdDir)
	}

	sort.Strings(files)
	return files, nil
}

func (sm *STSMode) runSTSBenchmark(config STSConfig, epdFiles []string) (*STSResults, error) {
	fmt.Println("Running STS benchmark...")
	fmt.Println("=======================")

	startTime := time.Now()

	engine := search.NewMinimaxEngine()
	engine.SetTranspositionTableSize(256)

	searchConfig := search.Config{
		MaxDepth: config.Depth,
		MaxTime:  time.Duration(config.Timeout) * time.Second,
	}

	scorer := epd.NewSTSScorerWithTTClear(engine, searchConfig, config.Verbose, true)

	results := &STSResults{
		Files:  make([]string, 0, len(epdFiles)),
		Config: config,
	}

	jsonl, err := bench.NewSTSResultsWriter(sm.rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open JSONL results file: %w", err)
	}
	defer func() {
		if err := jsonl.Close(); err != nil {
			slog.Warn("failed to close JSONL results file", "path", jsonl.Path, "error", err)
		}
	}()
	onResult := func(r epd.STSResult) {
		if err := jsonl.WriteLine(bench.NewSTSPositionRecord(r)); err != nil {
			slog.Warn("failed to write STS JSONL position record", "error", err)
		}
	}

	var allResults []epd.STSResult

	for _, epdFile := range epdFiles {
		fmt.Printf("Processing %s...\n", filepath.Base(epdFile))
		fmt.Println("==================================")

		content, err := os.ReadFile(filepath.Clean(epdFile))
		if err != nil {
			return nil, fmt.Errorf("failed to read EPD file %s: %w", epdFile, err)
		}

		positions, err := epd.ParseEPDFile(string(content))
		if err != nil {
			return nil, fmt.Errorf("failed to parse EPD file %s: %w", epdFile, err)
		}

		if config.MaxPositions > 0 && config.MaxPositions < len(positions) {
			positions = positions[:config.MaxPositions]
		}

		ctx := context.Background()
		fileResults := scorer.ScoreSuite(ctx, positions, filepath.Base(epdFile), onResult)

		results.Files = append(results.Files, filepath.Base(epdFile))
		results.TotalScore += fileResults.TotalScore
		results.MaxScore += fileResults.MaxScore
		results.PositionsTested += fileResults.PositionCount
		allResults = append(allResults, fileResults.Results...)

		fmt.Println("")
	}

	results.TotalTime = time.Since(startTime)
	results.ScorePercent = float64(results.TotalScore) / float64(results.MaxScore) * 100.0
	results.STSRating = bench.CalculateSTSRating(results.ScorePercent)

	agg := bench.ComputeSTSAggregates(allResults, results.TotalTime)
	results.CorrectMoves = agg.CorrectMoves
	results.NodesPerSecond = int64(agg.NodesPerSec)
	results.AverageDepth = agg.AvgDepth

	results.GitCommit = bench.GitCommit(sm.rootPath)
	results.JSONLFile = jsonl.Path

	epdDescription := fmt.Sprintf("STS1-%d (%d files)", len(results.Files), len(results.Files))
	notes := fmt.Sprintf("depth=%d, timeout=%ds, %d per file, %d files",
		results.Config.Depth, results.Config.Timeout, results.Config.MaxPositions, len(results.Files))
	avgTime := time.Duration(0)
	if results.PositionsTested > 0 {
		avgTime = results.TotalTime / time.Duration(results.PositionsTested)
	}
	summary := bench.STSSummaryRecord{
		Type:            "summary",
		Timestamp:       time.Now().Format("2006-01-02 15:04"),
		GitCommit:       results.GitCommit,
		Files:           results.Files,
		FileDescription: epdDescription,
		PositionCount:   results.PositionsTested,
		TotalScore:      results.TotalScore,
		MaxScore:        results.MaxScore,
		ScorePercent:    results.ScorePercent,
		CorrectMoves:    results.CorrectMoves,
		STSRating:       results.STSRating,
		Depth:           results.Config.Depth,
		TimeoutSeconds:  results.Config.Timeout,
		AvgTimeMS:       avgTime.Milliseconds(),
		TotalTimeMS:     results.TotalTime.Milliseconds(),
		NodesPerSecond:  agg.NodesPerSec,
		AverageDepth:    results.AverageDepth,
		Notes:           notes,
	}
	if err := jsonl.WriteLine(summary); err != nil {
		slog.Warn("failed to write STS JSONL summary record", "error", err)
	}

	results.summary = summary
	return results, nil
}

func (sm *STSMode) displayResults(results *STSResults) {
	fmt.Println("Aggregated STS Results Summary")
	fmt.Println("==============================")
	fmt.Printf("Files processed: %d (%s/STS*.epd)\n", len(results.Files), results.Config.EPDDir)
	fmt.Printf("Total positions: %d\n", results.PositionsTested)
	fmt.Printf("Total score: %d/%d (%.0f%%)\n", results.TotalScore, results.MaxScore, results.ScorePercent)
	fmt.Printf("Correct moves: %d/%d\n", results.CorrectMoves, results.PositionsTested)
	fmt.Printf("STS Rating: %d\n", results.STSRating)
	fmt.Printf("Total time: %v\n", results.TotalTime.Round(time.Second))

	avgTimePerPosition := results.TotalTime / time.Duration(results.PositionsTested)
	fmt.Printf("Average time per position: %v\n", avgTimePerPosition.Round(time.Millisecond))
	fmt.Printf("Average depth: %.1f\n", results.AverageDepth)
	fmt.Printf("Nodes per second: %s\n", bench.FormatNodeCount(float64(results.NodesPerSecond)))

	bench.ShowPerformanceCategory(results.STSRating)
}

func (sm *STSMode) saveResults(results *STSResults) error {
	resultsFile := results.Config.ResultsFile

	if err := os.MkdirAll(filepath.Dir(resultsFile), 0750); err != nil {
		return fmt.Errorf("failed to create results directory: %w", err)
	}

	if _, err := os.Stat(resultsFile); os.IsNotExist(err) {
		err := sm.createResultsFile(resultsFile)
		if err != nil {
			return err
		}
	}

	f, err := os.OpenFile(filepath.Clean(resultsFile), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	_, err = f.WriteString(bench.FormatSTSHistoryRow(results.summary) + "\n")
	return err
}

func (sm *STSMode) createResultsFile(filename string) error {
	f, err := os.Create(filepath.Clean(filename))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	header := `# STS Benchmark Results History

This file tracks the STS (Strategic Test Suite) performance of ChessEngine over time.

## Results Summary

| Date | Commit | EPD File | Positions | Score | Max | Percent | STS Rating | Correct | Depth | Timeout | Avg Time | Total Time | NPS | Avg Depth | Notes |
|------|--------|----------|-----------|-------|-----|---------|------------|---------|-------|---------|----------|------------|-----|-----------|-------|
`

	_, err = f.WriteString(header)
	return err
}
