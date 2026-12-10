// Package main runs the STS benchmark.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/AdamGriffiths31/ChessEngine/cmd/gchess/modes"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if err := modes.NewSTSMode().Run(); err != nil {
		fmt.Printf("Error running STS: %v\n", err)
		os.Exit(1)
	}
}
