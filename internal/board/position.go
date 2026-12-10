package board

// IsWhitePiece checks if a piece belongs to white
func IsWhitePiece(piece Piece) bool {
	return piece >= 'A' && piece <= 'Z'
}
