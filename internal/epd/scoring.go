package epd

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/search"
)

// STSResult represents the result of testing a single EPD position
type STSResult struct {
	Position      *Position
	EngineMoveStr string
	Score         int // Points scored (0-10)
	Result        search.Result
	TestDuration  time.Duration
}

// STSSuiteResult represents results from a complete test suite
type STSSuiteResult struct {
	SuiteName     string
	Results       []STSResult
	TotalScore    int
	MaxScore      int
	ScorePercent  float64
	PositionCount int
}

// STSScorer handles scoring EPD positions using an AI engine
type STSScorer struct {
	engine  *search.MinimaxEngine
	config  search.Config
	clearTT bool
}

// NewSTSScorer creates an STS scorer. With clearTT set, search state is
// cleared before each position.
func NewSTSScorer(engine *search.MinimaxEngine, config search.Config, clearTT bool) *STSScorer {
	return &STSScorer{engine: engine, config: config, clearTT: clearTT}
}

// ScorePosition tests a single EPD position and returns the result
func (scorer *STSScorer) ScorePosition(ctx context.Context, position *Position) STSResult {
	startTime := time.Now()

	player := movegen.SideToMove(position.Board)
	searchResult := scorer.engine.FindBestMove(ctx, position.Board, player, scorer.config)

	duration := time.Since(startTime)

	return STSResult{
		Position:      position,
		EngineMoveStr: searchResult.BestMove.UCI() + "/" + moveToAlgebraic(searchResult.BestMove),
		Score:         calculateScore(position, searchResult.BestMove),
		Result:        searchResult,
		TestDuration:  duration,
	}
}

func calculateScore(position *Position, engineMove board.Move) int {
	if len(position.MoveScores) > 0 {
		for _, moveScore := range position.MoveScores {
			if moveMatches(engineMove, moveScore.Move) {
				return moveScore.Points
			}
		}
	} else if position.BestMove != "" && moveMatches(engineMove, position.BestMove) {
		return 10
	}

	if position.AvoidMove != "" && moveMatches(engineMove, position.AvoidMove) {
		return 0
	}

	return 1
}

var sanPattern = regexp.MustCompile(`^([KQRBN])?([a-h])?([1-8])?x?([a-h][1-8])(?:=?([QRBNqrbn]))?$`)

func moveMatches(engineMove board.Move, expectedMove string) bool {
	expectedMove = strings.TrimRight(expectedMove, "+#!?")

	switch expectedMove {
	case "O-O", "0-0", "o-o":
		return isCastlingTo(engineMove, 6)
	case "O-O-O", "0-0-0", "o-o-o":
		return isCastlingTo(engineMove, 2)
	}

	return matchesSAN(engineMove, expectedMove)
}

func isCastlingTo(move board.Move, kingFile int8) bool {
	return (move.Piece == board.WhiteKing || move.Piece == board.BlackKing) &&
		move.From.File == 4 && move.To.File == kingFile && move.From.Rank == move.To.Rank
}

func matchesSAN(move board.Move, san string) bool {
	m := sanPattern.FindStringSubmatch(san)
	if m == nil {
		return false
	}
	piece, fromFile, fromRank, to, promotion := m[1], m[2], m[3], m[4], m[5]

	if move.To != board.NewSquare(int(to[0]-'a'), int(to[1]-'1')) {
		return false
	}
	if fromFile != "" && move.From.File != int8(fromFile[0]-'a') {
		return false
	}
	if fromRank != "" && move.From.Rank != int8(fromRank[0]-'1') {
		return false
	}

	isCoordinate := piece == "" && fromFile != "" && fromRank != ""
	if !isCoordinate {
		if piece == "" {
			piece = "P"
		}
		if strings.ToUpper(string(move.Piece)) != piece {
			return false
		}
	}

	if promotion == "" {
		return !move.HasPromotion()
	}
	return move.HasPromotion() && strings.EqualFold(string(move.Promotion), promotion)
}

// ScoreSuite runs a complete test suite and returns aggregated results.
func (scorer *STSScorer) ScoreSuite(ctx context.Context, positions []*Position, suiteName string) STSSuiteResult {
	results := make([]STSResult, 0, len(positions))
	totalScore := 0
	maxScore := len(positions) * 10

	for _, position := range positions {
		if scorer.clearTT {
			scorer.engine.ClearSearchState()
		}

		result := scorer.ScorePosition(ctx, position)
		results = append(results, result)
		totalScore += result.Score
	}

	scorePercent := float64(totalScore) / float64(maxScore) * 100.0

	return STSSuiteResult{
		SuiteName:     suiteName,
		Results:       results,
		TotalScore:    totalScore,
		MaxScore:      maxScore,
		ScorePercent:  scorePercent,
		PositionCount: len(positions),
	}
}

// moveToAlgebraic renders move in SAN for display, without disambiguation or check marks.
func moveToAlgebraic(move board.Move) string {
	if move.IsCastling {
		if move.To.File == 6 {
			return "O-O"
		}
		return "O-O-O"
	}

	algebraic := ""
	switch move.Piece {
	case board.WhitePawn, board.BlackPawn:
		if move.IsCapture {
			algebraic = string('a' + rune(move.From.File))
		}
	case 0: // no legal move
	default:
		algebraic = strings.ToUpper(string(move.Piece))
	}
	if move.IsCapture {
		algebraic += "x"
	}
	algebraic += move.To.String()
	if move.HasPromotion() {
		algebraic += "=" + strings.ToUpper(string(move.Promotion))
	}
	return algebraic
}
