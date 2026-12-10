//go:build goexperiment.simd && amd64

package nnue

import "simd/archsimd"

var simdKernels = archsimd.X86.AVX2()

func addColumn(acc, column *[Hidden]int16) {
	if simdKernels {
		addColumnSIMD(acc, column)
		return
	}
	addColumnScalar(acc, column)
}

func subColumn(acc, column *[Hidden]int16) {
	if simdKernels {
		subColumnSIMD(acc, column)
		return
	}
	subColumnScalar(acc, column)
}

func screluDot(us, them, usWeights, themWeights *[Hidden]int16) int64 {
	if simdKernels {
		return screluDotSIMD(us, them, usWeights, themWeights)
	}
	return screluDotScalar(us, them, usWeights, themWeights)
}

func addColumnSIMD(acc, column *[Hidden]int16) {
	for i := 0; i < Hidden; i += 16 {
		archsimd.LoadInt16x16(acc[i:]).Add(archsimd.LoadInt16x16(column[i:])).Store(acc[i:])
	}
}

func subColumnSIMD(acc, column *[Hidden]int16) {
	for i := 0; i < Hidden; i += 16 {
		archsimd.LoadInt16x16(acc[i:]).Sub(archsimd.LoadInt16x16(column[i:])).Store(acc[i:])
	}
}

func screluDotSIMD(us, them, usWeights, themWeights *[Hidden]int16) int64 {
	zero := archsimd.BroadcastInt16x16(0)
	top := archsimd.BroadcastInt16x16(QA)
	var sum archsimd.Int32x8
	for i := 0; i < Hidden; i += 16 {
		v := archsimd.LoadInt16x16(us[i:]).Max(zero).Min(top)
		sum = sum.Add(v.DotProductPairs(v.Mul(archsimd.LoadInt16x16(usWeights[i:]))))
		v = archsimd.LoadInt16x16(them[i:]).Max(zero).Min(top)
		sum = sum.Add(v.DotProductPairs(v.Mul(archsimd.LoadInt16x16(themWeights[i:]))))
	}
	quad := sum.GetLo().Add(sum.GetHi())
	return int64(quad.GetElem(0)) + int64(quad.GetElem(1)) + int64(quad.GetElem(2)) + int64(quad.GetElem(3))
}
