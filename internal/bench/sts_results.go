// Package bench provides chess engine benchmarking utilities: Strategic Test
// Suite (STS) scoring, mate suites, and SPRT testing.
package bench

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/epd"
)

// STSAggregates holds derived statistics computed from a set of scored STS
// results.
type STSAggregates struct {
	CorrectMoves int
	TotalNodes   int64
	AvgDepth     float64
	NodesPerSec  float64
}

// ComputeSTSAggregates derives per-run aggregates from a set of scored
// results (at least one) and the wall-clock time the run took.
func ComputeSTSAggregates(results []epd.STSResult, totalTime time.Duration) STSAggregates {
	var agg STSAggregates
	totalDepth := 0
	for _, r := range results {
		if r.Score == 10 {
			agg.CorrectMoves++
		}
		agg.TotalNodes += r.Result.Stats.NodesSearched
		totalDepth += r.Result.Stats.Depth
	}
	agg.AvgDepth = float64(totalDepth) / float64(len(results))
	if totalTime > 0 {
		agg.NodesPerSec = float64(agg.TotalNodes) / totalTime.Seconds()
	}
	return agg
}

// FormatNodeCount renders a node count with a K or M suffix.
func FormatNodeCount(nodes float64) string {
	switch {
	case nodes >= 1_000_000:
		return fmt.Sprintf("%.1fM", nodes/1_000_000)
	case nodes >= 1_000:
		return fmt.Sprintf("%.1fK", nodes/1_000)
	default:
		return fmt.Sprintf("%.0f", nodes)
	}
}

// CalculateSTSRating maps a truncated STS percent to the history-file rating.
func CalculateSTSRating(scorePercent float64) int {
	scorePercentInt := int(scorePercent)

	switch {
	case scorePercentInt >= 90:
		return 3400 + (scorePercentInt-90)*20/10
	case scorePercentInt >= 80:
		return 3200 + (scorePercentInt-80)*20/10
	case scorePercentInt >= 70:
		return 3000 + (scorePercentInt-70)*20/10
	case scorePercentInt >= 60:
		return 2700 + (scorePercentInt-60)*30/10
	case scorePercentInt >= 50:
		return 2400 + (scorePercentInt-50)*30/10
	default:
		return 2000 + scorePercentInt*8/10
	}
}

// ShowPerformanceCategory prints the rating band for an STS rating.
func ShowPerformanceCategory(rating int) {
	fmt.Printf("Performance Category: ")

	switch {
	case rating >= 3400:
		fmt.Printf("Elite (GM+ level)\n")
	case rating >= 3200:
		fmt.Printf("Very Strong (Strong GM level)\n")
	case rating >= 3000:
		fmt.Printf("Strong (IM+ level)\n")
	case rating >= 2700:
		fmt.Printf("Good (Expert+ level)\n")
	case rating >= 2400:
		fmt.Printf("Decent (Club level)\n")
	default:
		fmt.Printf("Weak (Beginner level)\n")
	}

	fmt.Printf("Reference: Stockfish 8+ typically scores 3300-3400+\n")
}

// GitCommit returns the short commit hash of the repository at rootPath, or
// "unknown" if it can't be determined (e.g. not a git checkout).
func GitCommit(rootPath string) string {
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	cmd.Dir = rootPath
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(output))
}
