//go:build goexperiment.simd && amd64

package nnue

import (
	"math/rand/v2"
	"testing"

	"simd/archsimd"

	"github.com/AdamGriffiths31/ChessEngine/internal/movegen"
	"github.com/AdamGriffiths31/ChessEngine/internal/testutil"
)

func TestSIMDKernelsFollowAVX2(t *testing.T) {
	if archsimd.X86.AVX2() != simdKernels {
		t.Fatalf("AVX2 is %v but simd kernels are %v", archsimd.X86.AVX2(), simdKernels)
	}
}

func TestSIMDFallbackMatchesEnabledKernels(t *testing.T) {
	if !archsimd.X86.AVX2() {
		if simdKernels {
			t.Fatal("kernels enabled without AVX2")
		}
		return
	}
	saved := simdKernels
	t.Cleanup(func() { simdKernels = saved })

	nets := []*Network{Default(), randomNetwork(6)}
	fens := []string{
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
		"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
	}
	gen := movegen.NewGenerator()
	for _, net := range nets {
		for seed, fen := range fens {
			rng := rand.New(rand.NewPCG(uint64(seed+3), 19))
			b := testutil.MustFromFEN(t, fen)
			simdEval := NewEvaluator(net)
			scalarEval := NewEvaluator(net)
			for ply := range 30 {
				simdKernels = true
				got := simdEval.Evaluate(b)
				simdKernels = false
				want := scalarEval.Evaluate(b)
				if got != want {
					t.Fatalf("net %d %s ply %d: simd %d scalar %d", seed, fen, ply, got, want)
				}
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
			}
		}
	}
}
