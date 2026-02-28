package penneys

// BulkRunner 负责跑多轮Penney游戏, 统计胜率.
type BulkRunner struct {
	rounds        int
	penneyFactory func() PenneyRound
}

// NewBulkRunner 创建一个BulkRunner, rounds是要跑的轮数, firstMover和secondMover分别是两位玩家选择的三连串.
func NewBulkRunner(firstMover, secondMover string, rounds int) (*BulkRunner, error) {
	if _, err := NewPenneyRound(firstMover, secondMover); err != nil {
		return nil, err
	}
	return &BulkRunner{
		rounds: rounds,
		penneyFactory: func() PenneyRound {
			round, _ := NewPenneyRound(firstMover, secondMover)
			return *round
		},
	}, nil
}

// GetWinRate 跑多轮Penney游戏, 统计secondMover的胜率.
func (b *BulkRunner) GetWinRate() (float64, error) {
	winCount := 0
	for i := 0; i < b.rounds; i++ {
		round := b.penneyFactory()
		win, err := round.IsWin()
		if err != nil {
			return 0, err
		}
		if win {
			winCount++
		}
	}
	winRate := float64(winCount) / float64(b.rounds)
	return winRate, nil
}
