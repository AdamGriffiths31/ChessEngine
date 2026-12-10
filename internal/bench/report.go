// Package bench provides chess engine benchmarking utilities: Strategic Test
// Suite (STS) scoring and SPRT testing.
package bench

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// GenerateReport regenerates the STS history table from the JSONL
// result files under resultsDir.
func GenerateReport(resultsDir string) (string, error) {
	stsTable, err := generateSTSHistoryTable(resultsDir)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("# ChessEngine Benchmark History (regenerated)\n\n")
	fmt.Fprintf(&b, "Regenerated from %s at %s.\n\n", resultsDir, time.Now().Format("2006-01-02 15:04"))
	b.WriteString(stsTable)
	return b.String(), nil
}

// generateSTSHistoryTable builds a markdown table (one row per file) from
// the trailing summary line of every sts_*.jsonl file under resultsDir.
func generateSTSHistoryTable(resultsDir string) (string, error) {
	pattern := filepath.Join(resultsDir, "sts_*.jsonl")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return "", fmt.Errorf("failed to glob %s: %w", pattern, err)
	}
	sort.Strings(files)

	var b strings.Builder
	b.WriteString("## STS Benchmark Results History\n\n")
	b.WriteString("This table tracks the STS (Strategic Test Suite) performance of ChessEngine over time.\n")
	b.WriteString("Regenerated from tools/results/sts_*.jsonl (JSONL-era runs only; historical rows predating\n")
	b.WriteString("per-run JSONL output are not reproduced here).\n\n")
	b.WriteString("| Date | Commit | EPD File | Positions | Score | Max | Percent | STS Rating | Correct | Depth | Timeout | Avg Time | Total Time | NPS | Avg Depth | Notes |\n")
	b.WriteString("|------|--------|----------|-----------|-------|-----|---------|------------|---------|-------|---------|----------|------------|-----|-----------|-------|\n")

	for _, f := range files {
		summary, err := readSTSSummary(resultsDir, filepath.Base(f))
		if err != nil {
			slog.Warn("bench report: skipping STS results file", "path", f, "error", err)
			continue
		}
		b.WriteString(FormatSTSHistoryRow(summary))
		b.WriteString("\n")
	}

	return b.String(), nil
}

func readSTSSummary(resultsDir, name string) (STSSummaryRecord, error) {
	root, err := os.OpenRoot(resultsDir)
	if err != nil {
		return STSSummaryRecord{}, fmt.Errorf("failed to open %s: %w", resultsDir, err)
	}
	defer func() { _ = root.Close() }()

	data, err := root.ReadFile(name)
	if err != nil {
		return STSSummaryRecord{}, fmt.Errorf("failed to read %s: %w", name, err)
	}

	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		var summary STSSummaryRecord
		if err := json.Unmarshal([]byte(line), &summary); err != nil {
			return STSSummaryRecord{}, fmt.Errorf("failed to parse last line of %s: %w", name, err)
		}
		if summary.Type != "summary" {
			return STSSummaryRecord{}, fmt.Errorf("last line of %s is not a summary record (type=%q)", name, summary.Type)
		}
		return summary, nil
	}
	return STSSummaryRecord{}, fmt.Errorf("%s has no data lines", name)
}

// FormatSTSHistoryRow renders one STS history markdown row.
func FormatSTSHistoryRow(s STSSummaryRecord) string {
	avgTime := (time.Duration(s.AvgTimeMS) * time.Millisecond).Round(time.Millisecond)
	totalTime := (time.Duration(s.TotalTimeMS) * time.Millisecond).Round(time.Second)

	return fmt.Sprintf("| %s | %s | %s | %d | %d | %d | %.0f%% | %d | %d | %d | %ds | %v | %v | %s | %.1f | %s |",
		s.Timestamp,
		s.GitCommit,
		s.FileDescription,
		s.PositionCount,
		s.TotalScore,
		s.MaxScore,
		s.ScorePercent,
		s.STSRating,
		s.CorrectMoves,
		s.Depth,
		s.TimeoutSeconds,
		avgTime,
		totalTime,
		FormatNodeCount(s.NodesPerSecond),
		s.AverageDepth,
		s.Notes,
	)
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
