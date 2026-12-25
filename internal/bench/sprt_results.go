package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SPRTResultsLogger logs SPRT run results to markdown and JSONL files.
type SPRTResultsLogger struct {
	mdFile   string
	jsonFile string
}

// NewSPRTResultsLogger creates a new SPRT results logger.
func NewSPRTResultsLogger(rootPath string) *SPRTResultsLogger {
	return &SPRTResultsLogger{
		mdFile:   filepath.Join(rootPath, "tools", "results", "sprt_history.md"),
		jsonFile: filepath.Join(rootPath, "tools", "results", "sprt_results.jsonl"),
	}
}

// LogResult appends result to sprt_history.md (a markdown summary table)
// and sprt_results.jsonl (one JSON object per run with full detail).
func (rl *SPRTResultsLogger) LogResult(result *SPRTResult) error {
	if err := rl.ensureHistoryFile(); err != nil {
		return fmt.Errorf("failed to prepare sprt_history.md: %w", err)
	}

	mdFile, err := os.OpenFile(rl.mdFile, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open sprt_history.md: %w", err)
	}
	defer func() { _ = mdFile.Close() }()
	if _, err := mdFile.WriteString(rl.formatMarkdownEntry(result) + "\n"); err != nil {
		return fmt.Errorf("failed to write to sprt_history.md: %w", err)
	}

	jsonLine, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to marshal SPRT result: %w", err)
	}
	jsonFile, err := os.OpenFile(rl.jsonFile, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return fmt.Errorf("failed to open sprt_results.jsonl: %w", err)
	}
	defer func() { _ = jsonFile.Close() }()
	if _, err := jsonFile.Write(append(jsonLine, '\n')); err != nil {
		return fmt.Errorf("failed to write to sprt_results.jsonl: %w", err)
	}

	return nil
}

const sprtHistoryHeader = `# SPRT Regression Test Results

This file tracks SPRT (Sequential Probability Ratio Test) runs comparing
a baseline and candidate ChessEngine build.

## fastchess runs (pentanomial, normalized Elo)

| Date | Verdict | LLR | Bounds | W-L-D | Ptnml(0-2) | Games | TC | nElo0/nElo1 |
|------|---------|-----|--------|-------|------------|-------|-----|-------------|
`

// ensureHistoryFile creates sprt_history.md with its table header if it is missing.
func (rl *SPRTResultsLogger) ensureHistoryFile() error {
	if err := os.MkdirAll(filepath.Dir(rl.mdFile), 0750); err != nil {
		return fmt.Errorf("failed to create results directory: %w", err)
	}
	_, err := os.Stat(rl.mdFile)
	if os.IsNotExist(err) {
		return os.WriteFile(rl.mdFile, []byte(sprtHistoryHeader), 0600)
	}
	return err
}

func (rl *SPRTResultsLogger) formatMarkdownEntry(result *SPRTResult) string {
	p := result.Pentanomial
	return fmt.Sprintf("| %s | %s | %.2f | [%.2f, %.2f] | %d-%d-%d | [%d, %d, %d, %d, %d] | %d | %s | %g/%g |",
		result.Timestamp,
		result.Verdict.String(),
		result.LLR,
		result.LBound, result.UBound,
		result.Wins, result.Losses, result.Draws,
		p[0], p[1], p[2], p[3], p[4],
		result.GamesTotal,
		result.Config.TimeControl,
		result.Config.Elo0, result.Config.Elo1,
	)
}
