package uci

import (
	"context"
	"log/slog"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

// Book outcomes recorded for one move.
const (
	BookHit           = "hit"
	BookNotConfigured = "not_configured"
	BookNoEntry       = "no_entry"
	BookLeft          = "left_book"
)

// Ponder outcomes recorded for one move.
const (
	PonderNone = "none"
	PonderHit  = "hit"
	PonderMiss = "miss"
)

type bookOutcome struct {
	Used   bool
	Reason string
}

type moveLog struct {
	fen     string
	player  movegen.Player
	params  SearchParams
	budget  time.Duration
	soft    time.Duration
	elapsed time.Duration
	move    string
	result  search.Result
	book    bookOutcome
	ponder  string
}

func (ue *Engine) logMove(m moveLog) {
	ctx := context.Background()
	if !slog.Default().Enabled(ctx, slog.LevelInfo) {
		return
	}

	stats := m.result.Stats
	var nps int64
	if secs := m.elapsed.Seconds(); secs > 0 {
		nps = int64(float64(stats.NodesSearched) / secs)
	}

	side := "black"
	if m.player == movegen.White {
		side = "white"
	}

	attrs := []slog.Attr{
		slog.String("session", ue.session),
		slog.Int("game", ue.gameNumber),
		slog.Int("move_number", ue.moveNumber),
		slog.String("fen", m.fen),
		slog.String("side", side),
		slog.String("move", m.move),
		slog.String("ponder", m.ponder),
		slog.Int("score_cp_stm", int(m.result.Score)),
		slog.Int("depth", stats.Depth),
		slog.Int64("nodes", stats.NodesSearched),
		slog.Int64("nps", nps),
		slog.Int64("elapsed_ms", m.elapsed.Milliseconds()),
		slog.Int64("budget_ms", m.budget.Milliseconds()),
		slog.Int64("soft_ms", m.soft.Milliseconds()),
		slog.Group("clock",
			slog.Int64("wtime_ms", m.params.WTime.Milliseconds()),
			slog.Int64("btime_ms", m.params.BTime.Milliseconds()),
			slog.Int64("winc_ms", m.params.WInc.Milliseconds()),
			slog.Int64("binc_ms", m.params.BInc.Milliseconds()),
			slog.Int64("movetime_ms", m.params.MoveTime.Milliseconds()),
			slog.Int("depth_limit", m.params.Depth),
			slog.Int("movestogo", m.params.MovesToGo),
			slog.Bool("infinite", m.params.Infinite),
		),
		slog.Group("book",
			slog.Bool("used", m.book.Used),
			slog.String("reason", m.book.Reason),
		),
	}

	tt := ue.searchEngine.TTStats()
	attrs = append(attrs, slog.Group("tt_cumulative",
		slog.Uint64("hits", tt.Hits),
		slog.Uint64("misses", tt.Misses),
		slog.Uint64("collisions", tt.Collisions),
		slog.Float64("hit_rate_pct", tt.HitRate),
	))

	attrs = append(attrs, slog.Any("search", stats))

	slog.LogAttrs(ctx, slog.LevelInfo, "move", attrs...)
}
