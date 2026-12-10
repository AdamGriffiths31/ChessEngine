//go:build !goexperiment.simd || !amd64

package nnue

func addColumn(acc, column *[Hidden]int16) {
	addColumnScalar(acc, column)
}

func subColumn(acc, column *[Hidden]int16) {
	subColumnScalar(acc, column)
}

func screluDot(us, them, usWeights, themWeights *[Hidden]int16) int64 {
	return screluDotScalar(us, them, usWeights, themWeights)
}
