package search

func (m *searchState) seedRepetitionHistory(history []uint64) {
	if len(history) > MaxGamePly {
		history = history[len(history)-MaxGamePly:]
	}
	copy(m.zobristHistory[:], history)
	m.zobristHistoryPly = uint16(len(history) - 1)
	m.repetitionRootPly = m.zobristHistoryPly
}

func (m *searchState) addHistory(hash uint64) {
	if m.zobristHistoryPly < MaxGamePly-1 {
		m.zobristHistoryPly++
		m.zobristHistory[m.zobristHistoryPly] = hash
	}
}

func (m *searchState) removeHistory() {
	if m.zobristHistoryPly > 0 {
		m.zobristHistoryPly--
	}
}

func (m *searchState) isDrawByRepetition(currentHash uint64, halfMoveClock int) bool {
	historyPly := int(m.zobristHistoryPly)
	gameMatches := 0
	for repPly := max(historyPly-halfMoveClock, 0); repPly < historyPly; repPly++ {
		if m.zobristHistory[repPly] != currentHash {
			continue
		}
		if repPly >= int(m.repetitionRootPly) {
			return true
		}
		gameMatches++
	}
	return gameMatches >= 2
}
