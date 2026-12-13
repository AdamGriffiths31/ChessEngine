package book

import _ "embed"

//go:embed default.bin
var defaultBookFile []byte

// Builtin names the book built into the binary, in place of a file path.
const Builtin = "builtin"

func openBook(file string) (*PolyglotBook, error) {
	pb := NewPolyglotBook()
	if file == Builtin {
		return pb, pb.load(defaultBookFile)
	}
	return pb, pb.LoadFromFile(file)
}
