//go:build goexperiment.simd && amd64

package nnue

import "testing"

func TestKernelsWithoutAVX2MatchScalarFormula(t *testing.T) {
	saved := simdKernels
	t.Cleanup(func() { simdKernels = saved })
	simdKernels = false
	TestKernelsMatchScalarFormula(t)
}
