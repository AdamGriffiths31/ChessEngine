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

	var (
		rawLog                     lineRing
		latestStatus               sprtStatus
		verdict                    SPRTVerdict
		wins, losses, draws, total int
		pentanomial                [5]int
		parseErr                   error
	)

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		rawLog.add(line)

		if status, ok := parseSPRTStatus(line); ok {
			latestStatus = status
		}
		if stop, ok := parseSPRTStop(line); ok {
			verdict = stop
		}
		if m := gamesPattern.FindStringSubmatch(line); m != nil {
			if n, err := parseIntMatches(m); err != nil {
				parseErr = err
			} else {
				total, wins, losses, draws = n[0], n[1], n[2], n[3]
			}
		}
		if m := pentanomialPattern.FindStringSubmatch(line); m != nil {
			if n, err := parseIntMatches(m); err != nil {
				parseErr = err
			} else {
				copy(pentanomial[:], n)
			}
		}
	}

	scanErr := scanner.Err()
	if scanErr != nil {
		_, _ = io.Copy(io.Discard, stdout)
	}

	waitErr := cmd.Wait()
	duration := time.Since(start)

	result := &SPRTResult{
		Verdict:     verdict,
		LLR:         latestStatus.llr,
		LBound:      latestStatus.lbound,
		UBound:      latestStatus.ubound,
		Wins:        wins,
		Losses:      losses,
		Draws:       draws,
		GamesTotal:  total,
		Pentanomial: pentanomial,
		Config:      cfg,
		Timestamp:   start.Format("20060102_150405"),
		Duration:    duration,
	}

	if ctx.Err() != nil {
		return result, fmt.Errorf("SPRT run cancelled: %w", ctx.Err())
	}
	if waitErr != nil {
		return result, fmt.Errorf("fastchess exited with error: %w\nlast output:\n%s", waitErr, rawLog.String())
	}
	if scanErr != nil {
		return result, fmt.Errorf("failed to read fastchess output: %w", scanErr)
	}
	if parseErr != nil {
		return result, fmt.Errorf("failed to parse fastchess output: %w", parseErr)
	}

	return result, nil
}

const sprtErrorTailLines = 20

// lineRing is the last sprtErrorTailLines lines of a fastchess log.
// String keeps a trailing newline until a line falls out of the window.
type lineRing struct {
	buf  []string
	next int
	n    int
	drop bool
}

func (r *lineRing) add(line string) {
	if r.buf == nil {
		r.buf = make([]string, sprtErrorTailLines)
	}
	if r.n < sprtErrorTailLines {
		r.buf[r.n] = line
		r.n++
		return
	}
	r.buf[r.next] = line
	r.next = (r.next + 1) % sprtErrorTailLines
	r.drop = true
}

func (r *lineRing) String() string {
	if r.n == 0 {
		return ""
	}
	lines := make([]string, r.n)
	if !r.drop {
		copy(lines, r.buf[:r.n])
		return strings.Join(lines, "\n") + "\n"
	}
	for i := range r.n {
		lines[i] = r.buf[(r.next+i)%sprtErrorTailLines]
	}
	return strings.Join(lines, "\n")
}
