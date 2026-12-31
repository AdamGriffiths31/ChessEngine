package bench

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const sprtErrorTailLines = 20

// RunSPRT runs fastchess with cfg, streaming its stdout to os.Stdout
// (so a long-running SPRT test is observable live) while tracking the
// latest SPRT status, score and pentanomial lines. It returns once fastchess's
// process exits.
func RunSPRT(ctx context.Context, cfg SPRTConfig) (*SPRTResult, error) {
	if _, err := os.Stat(cfg.BasePath); err != nil {
		return nil, fmt.Errorf("base binary not found at %s: %w", cfg.BasePath, err)
	}
	if _, err := os.Stat(cfg.DevPath); err != nil {
		return nil, fmt.Errorf("dev binary not found at %s: %w", cfg.DevPath, err)
	}
	if _, err := os.Stat(cfg.OpeningsFile); err != nil {
		return nil, fmt.Errorf("openings file not found at %s: %w", cfg.OpeningsFile, err)
	}
	if _, err := os.Stat(cfg.Fastchess); err != nil {
		return nil, fmt.Errorf("fastchess not found at %s: %w", cfg.Fastchess, err)
	}

	start := time.Now()
	args := BuildSPRTArgs(cfg)
	cmd := exec.CommandContext(ctx, cfg.Fastchess, args...) //nolint:gosec // fastchess and its args are the operator's configured match

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start fastchess: %w", err)
	}

	result := &SPRTResult{Config: cfg, Timestamp: start.Format("20060102_150405")}
	var tail []string // last lines of output, for the error message

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		if len(tail) == sprtErrorTailLines {
			tail = tail[1:]
		}
		tail = append(tail, line)

		if status, ok := parseSPRTStatus(line); ok {
			result.LLR, result.LBound, result.UBound = status.llr, status.lbound, status.ubound
		}
		if stop, ok := parseSPRTStop(line); ok {
			result.Verdict = stop
		}
		if m := gamesPattern.FindStringSubmatch(line); m != nil {
			n := parseIntMatches(m)
			result.GamesTotal, result.Wins, result.Losses, result.Draws = n[0], n[1], n[2], n[3]
		}
		if m := pentanomialPattern.FindStringSubmatch(line); m != nil {
			copy(result.Pentanomial[:], parseIntMatches(m))
		}
	}

	scanErr := scanner.Err()
	if scanErr != nil {
		_, _ = io.Copy(io.Discard, stdout)
	}

	waitErr := cmd.Wait()
	result.Duration = time.Since(start)

	if ctx.Err() != nil {
		return result, fmt.Errorf("SPRT run cancelled: %w", ctx.Err())
	}
	if waitErr != nil {
		return result, fmt.Errorf("fastchess exited with error: %w\nlast output:\n%s", waitErr, strings.Join(tail, "\n"))
	}
	if scanErr != nil {
		return result, fmt.Errorf("failed to read fastchess output: %w", scanErr)
	}

	return result, nil
}
