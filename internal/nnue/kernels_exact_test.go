package nnue

import (
	"math/rand/v2"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/board"
	"github.com/AdamGriffiths31/ChessEngine/internal/eval"
	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func scalarClamp(v int16) int64 {
	if v < 0 {
		v = 0
	}
	if v > QA {
		v = QA
	}
	return int64(v)
}

func scalarScreluDot(us, them, usWeights, themWeights *[Hidden]int16) int64 {
	var total int64
	for i := range us {
		v := scalarClamp(us[i])
		total += v * v * int64(usWeights[i])
		v = scalarClamp(them[i])
		total += v * v * int64(themWeights[i])
	}
	return total
}

func scalarAdd(acc, column *[Hidden]int16) {
	for i := range acc {
		acc[i] += column[i]
	}
}

func scalarSub(acc, column *[Hidden]int16) {
	for i := range acc {
		acc[i] -= column[i]
	}
}

func TestKernelsMatchScalarFormula(t *testing.T) {
	rng := rand.New(rand.NewPCG(99, 7))
	var acc, col, us, them, uw, tw [Hidden]int16
	for trial := range 400 {
		for i := range acc {
			acc[i] = int16(rng.IntN(1 << 16))
			col[i] = int16(rng.IntN(1 << 16))
			us[i] = int16(rng.IntN(2001) - 800)
			them[i] = int16(rng.IntN(2001) - 800)
			uw[i] = int16(rng.IntN(255) - 127)
			tw[i] = int16(rng.IntN(255) - 127)
		}
		got, want := acc, acc
		addColumn(&got, &col)
		scalarAdd(&want, &col)
		if got != want {
			t.Fatalf("add trial %d", trial)
		}
		subColumn(&got, &col)
		scalarSub(&want, &col)
		if got != want {
			t.Fatalf("sub trial %d", trial)
		}
		if got, want := screluDot(&us, &them, &uw, &tw), scalarScreluDot(&us, &them, &uw, &tw); got != want {
			t.Fatalf("dot trial %d: got %d want %d", trial, got, want)
		}
	}
}

func scalarColumn(net *Network, feature int) *[Hidden]int16 {
	base := feature * Hidden
	return (*[Hidden]int16)(net.FeatureWeights[base : base+Hidden])
}

func scalarEvaluate(net *Network, b *board.Board) eval.EvaluationScore {
	var acc [2][Hidden]int16
	acc[0] = net.FeatureBias
	acc[1] = net.FeatureBias
	for piece := range b.PieceBitboards {
		bb := b.PieceBitboards[piece]
		for bb != 0 {
			var sq int
			sq, bb = bb.PopLSB()
			scalarAdd(&acc[0], scalarColumn(net, FeatureIndex(piece, sq, 0)))
			scalarAdd(&acc[1], scalarColumn(net, FeatureIndex(piece, sq, 1)))
		}
	}
	w := &net.OutputWeights
	us, them := 0, 1
	if b.GetSideToMove() != "w" {
		us, them = 1, 0
	}
	sum := scalarScreluDot(&acc[us], &acc[them], (*[Hidden]int16)(w[:Hidden]), (*[Hidden]int16)(w[Hidden:]))/QA + int64(net.OutputBias)
	score := int(sum * Scale / (QA * QB))
	if b.GetSideToMove() != "w" {
		score = -score
	}
	return eval.EvaluationScore(score)
}

func TestEvaluateMatchesScalarFormula(t *testing.T) {
	nets := []*Network{Default(), randomNetwork(4), randomNetwork(11)}
	fens := []string{
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
		"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
		"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
		"8/8/8/8/8/7k/8/K6R w - - 0 1",
	}
	gen := movegen.NewGenerator()
	for _, net := range nets {
		incremental := NewEvaluator(net)
		for seed, fen := range fens {
			rng := rand.New(rand.NewPCG(uint64(seed+1), uint64(seed+9)))
			b := testutil.MustFromFEN(t, fen)
			if got, want := incremental.Evaluate(b), scalarEvaluate(net, b); got != want {
				t.Fatalf("net seed %d %s: eval %d scalar %d", seed, fen, got, want)
			}
			for ply := range 40 {
				player := movegen.White
				if b.GetSideToMove() == "b" {
					player = movegen.Black
				}
				legal := gen.GenerateAllMoves(b, player)
				if legal.Count == 0 {
					movegen.ReleaseMoveList(legal)
					break
				}
				move := legal.Moves[rng.IntN(legal.Count)]
				movegen.ReleaseMoveList(legal)
				if _, err := b.MakeMoveWithUndo(move); err != nil {
					t.Fatal(err)
				}
				if got, want := incremental.Evaluate(b), scalarEvaluate(net, b); got != want {
					t.Fatalf("net seed %d %s ply %d: eval %d scalar %d", seed, fen, ply, got, want)
				}
				fresh := NewEvaluator(net)
				if got, want := fresh.Evaluate(b), scalarEvaluate(net, b); got != want {
					t.Fatalf("net seed %d %s ply %d fresh: eval %d scalar %d", seed, fen, ply, got, want)
				}
			}
		}
	}
}
