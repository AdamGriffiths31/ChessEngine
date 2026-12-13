package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/epd"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

func runProfile(args []string) error {
	fs := flag.NewFlagSet("bench profile", flag.ExitOnError)
	var (
		stsFile     = fs.String("file", "", "STS EPD file to benchmark")
		position    = fs.Int("pos", 1, "Position number in the file (1-based)")
		count       = fs.Int("count", 1, "Number of positions to sample evenly across the file, profiled as one combined capture (ignores -pos when > 1)")
		searchTime  = fs.Duration("time", 10*time.Second, "Search time per position")
		cpuProfile  = fs.String("cpuprofile", "", "Write CPU profile to file")
		memProfile  = fs.String("memprofile", "", "Write memory profile to file")
		ttSize      = fs.Int("tt", 256, "Transposition table size in MB")
		showDetails = fs.Bool("details", false, "Show detailed search information")
		hce         = fs.Bool("hce", false, "Use the hand-written eval instead of the built-in network")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *stsFile == "" {
		return fmt.Errorf("please specify an STS file with -file")
	}

	content, err := os.ReadFile(*stsFile)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	positions, err := epd.ParseEPDFile(string(content))
	if err != nil {
		return fmt.Errorf("failed to parse EPD file: %w", err)
	}

	indices := []int{*position - 1}
	if *count > 1 {
		indices = evenlySpacedIndices(*count, len(positions))
	} else if *position < 1 || *position > len(positions) {
		return fmt.Errorf("position %d out of range (1-%d)", *position, len(positions))
	}

	// Allocate the table before profiling starts, so its setup stays out of the capture.
	engine := search.NewMinimaxEngine()
	engine.SetTranspositionTableSize(*ttSize)
	if *hce {
		engine.SetEvaluator(eval.NewEvaluator())
	}
	scorer := epd.NewSTSScorerWithTTClear(engine, search.Config{MaxDepth: 999, MaxTime: *searchTime}, false, false)

	fmt.Printf("\nProfiling %d position(s) from %s (of %d total)\n", len(indices), *stsFile, len(positions))
	fmt.Printf("Search time per position: %v, TT: %dMB\n\n", *searchTime, *ttSize)

	if *cpuProfile != "" {
		f, err := os.Create(filepath.Clean(*cpuProfile))
		if err != nil {
			return fmt.Errorf("failed to create CPU profile: %w", err)
		}
		defer func() { _ = f.Close() }()
		if err := pprof.StartCPUProfile(f); err != nil {
			return fmt.Errorf("failed to start CPU profile: %w", err)
		}
	}

	var totals search.Stats
	var totalDuration time.Duration
	var totalTTHits, totalTTMisses uint64
	points := 0
	for i, idx := range indices {
		if i > 0 {
			engine.ClearSearchState()
		}
		r := scorer.ScorePosition(context.Background(), positions[idx])
		s := r.Result.Stats

		fmt.Printf("[%d/%d] pos %d (%s): move=%s depth=%d nodes=%d nps=%.0f score=%d/10\n",
			i+1, len(indices), idx+1, r.Position.ID, r.EngineMoveStr, s.Depth, s.NodesSearched,
			float64(s.NodesSearched)/r.TestDuration.Seconds(), r.Score)

		points += r.Score
		totalDuration += r.TestDuration
		totals.NodesSearched += s.NodesSearched
		totals.NullMoves += s.NullMoves
		totals.NullCutoffs += s.NullCutoffs
		totals.LMRReductions += s.LMRReductions
		totals.LMRReSearches += s.LMRReSearches
		tt := engine.TTStats()
		totalTTHits += tt.Hits
		totalTTMisses += tt.Misses
	}

	if *cpuProfile != "" {
		pprof.StopCPUProfile()
	}

	fmt.Printf("\nAggregate: %d positions, %d nodes, %.0f avg NPS, %v total time\n",
		len(indices), totals.NodesSearched, float64(totals.NodesSearched)/totalDuration.Seconds(), totalDuration)
	fmt.Printf("STS score: %d/%d\n", points, 10*len(indices))
	if *showDetails {
		fmt.Printf("\nAggregate Statistics:\n")
		fmt.Printf("Null moves: %d\n", totals.NullMoves)
		fmt.Printf("Null cutoffs: %d\n", totals.NullCutoffs)
		fmt.Printf("LMR reductions: %d\n", totals.LMRReductions)
		fmt.Printf("LMR re-searches: %d\n", totals.LMRReSearches)
		if totalTTHits+totalTTMisses > 0 {
			fmt.Printf("TT hit rate: %.1f%%\n", 100*float64(totalTTHits)/float64(totalTTHits+totalTTMisses))
		}
	}

	if *cpuProfile != "" {
		fmt.Printf("\nCPU profile written to %s\n", *cpuProfile)
		fmt.Printf("Analyze with: go tool pprof -http=:8080 %s\n", *cpuProfile)
	}
	if *memProfile != "" {
		f, err := os.Create(filepath.Clean(*memProfile))
		if err != nil {
			return fmt.Errorf("failed to create memory profile: %w", err)
		}
		defer func() { _ = f.Close() }()
		runtime.GC()
		if err := pprof.WriteHeapProfile(f); err != nil {
			return fmt.Errorf("failed to write memory profile: %w", err)
		}
		fmt.Printf("Memory profile written to %s\n", *memProfile)
		fmt.Printf("Analyze with: go tool pprof -http=:8080 %s\n", *memProfile)
	}
	return nil
}

func evenlySpacedIndices(count, total int) []int {
	if total <= 0 {
		return nil
	}
	if count >= total {
		indices := make([]int, total)
		for i := range indices {
			indices[i] = i
		}
		return indices
	}
	if count == 1 {
		return []int{0}
	}
	indices := make([]int, 0, count)
	step := float64(total-1) / float64(count-1)
	for i := range count {
		indices = append(indices, int(math.Round(float64(i)*step)))
	}
	return indices
}
