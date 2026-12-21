// Package uci speaks the Universal Chess Interface.
package uci

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

// Command is one UCI line split into a name and its arguments.
type Command struct {
	Name string
	Args []string
}

// SearchParams is the parsed form of a go command.
type SearchParams struct {
	Depth     int
	MoveTime  time.Duration
	Infinite  bool
	Ponder    bool
	WTime     time.Duration
	BTime     time.Duration
	WInc      time.Duration
	BInc      time.Duration
	MovesToGo int
	Nodes     int64
}

// ParseCommand splits a UCI line into its name and arguments.
func ParseCommand(input string) Command {
	parts := strings.Fields(strings.TrimSpace(input))
	if len(parts) == 0 {
		return Command{Name: "", Args: []string{}}
	}

	return Command{
		Name: parts[0],
		Args: parts[1:],
	}
}

// ParsePosition reads a position command into a FEN and the moves that follow it.
func ParsePosition(args []string) (fen string, moves []string, err error) {
	if len(args) == 0 {
		return "", nil, fmt.Errorf("position command requires arguments")
	}

	switch args[0] {
	case "startpos":
		fen = board.StartFEN
		args = args[1:]
	case "fen":
		if len(args) < 7 {
			return "", nil, fmt.Errorf("fen position requires 6 parts")
		}
		fen = strings.Join(args[1:7], " ")
		args = args[7:]
	default:
		return "", nil, fmt.Errorf("position must start with 'startpos' or 'fen'")
	}

	if len(args) > 0 && args[0] == "moves" {
		moves = args[1:]
	}

	return fen, moves, nil
}

// ParseGo reads a go command. A value that does not parse is left at zero.
func ParseGo(args []string) SearchParams {
	params := SearchParams{}

	for i := 0; i < len(args); i++ {
		switch name := args[i]; name {
		case "infinite":
			params.Infinite = true
		case "ponder":
			params.Ponder = true
		case "depth", "movetime", "wtime", "btime", "winc", "binc", "movestogo", "nodes":
			if i+1 < len(args) {
				if n, err := strconv.ParseInt(args[i+1], 10, 64); err == nil {
					params.set(name, n)
				}
				i++
			}
		}
	}

	return params
}

func (p *SearchParams) set(name string, n int64) {
	ms := time.Duration(n) * time.Millisecond
	switch name {
	case "depth":
		p.Depth = int(n)
	case "movetime":
		p.MoveTime = ms
	case "wtime":
		p.WTime = ms
	case "btime":
		p.BTime = ms
	case "winc":
		p.WInc = ms
	case "binc":
		p.BInc = ms
	case "movestogo":
		p.MovesToGo = int(n)
	case "nodes":
		p.Nodes = n
	}
}

// FormatBestMove formats a bestmove line. An empty ponder move is omitted.
func FormatBestMove(move, ponder string) string {
	if ponder != "" {
		return fmt.Sprintf("bestmove %s ponder %s", move, ponder)
	}
	return fmt.Sprintf("bestmove %s", move)
}

func formatScore(score int) string {
	if moves, ok := search.MateMoves(score); ok {
		return fmt.Sprintf("mate %d", moves)
	}
	return fmt.Sprintf("cp %d", score)
}

// FormatInfo formats one info line from a finished search.
func FormatInfo(depth int, score int, nodes int64, elapsed time.Duration, pv string) string {
	timeMs := int(elapsed.Milliseconds())
	nps := int64(0)
	if timeMs > 0 {
		nps = (nodes * 1000) / int64(timeMs)
	}

	info := fmt.Sprintf("info depth %d score %s nodes %d time %d nps %d",
		depth, formatScore(score), nodes, timeMs, nps)

	if pv != "" {
		info += fmt.Sprintf(" pv %s", pv)
	}

	return info
}

// ParseSetOption reads a setoption command.
func ParseSetOption(args []string) (name, value string, err error) {
	nameIndex := -1
	valueIndex := -1

	for i, arg := range args {
		if arg == "name" && i+1 < len(args) {
			nameIndex = i + 1
		}
		if arg == "value" && i+1 < len(args) {
			valueIndex = i + 1
		}
	}

	if nameIndex == -1 {
		return "", "", fmt.Errorf("setoption command missing name")
	}

	var nameParts []string
	for i := nameIndex; i < len(args) && args[i] != "value"; i++ {
		nameParts = append(nameParts, args[i])
	}
	name = strings.Join(nameParts, " ")

	if valueIndex != -1 {
		var valueParts []string
		for i := valueIndex; i < len(args); i++ {
			valueParts = append(valueParts, args[i])
		}
		value = strings.Join(valueParts, " ")
	}

	return name, value, nil
}
