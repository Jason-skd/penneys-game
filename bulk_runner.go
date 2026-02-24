package main

// BulkRunner 负责跑多轮Penney游戏, 统计胜率.
type BulkRunner struct {
	Rounds int
	penney func() PenneyRound
}

// NewBulkRunner 创建一个BulkRunner, rounds是要跑的轮数, firstMover和secondMover分别是两位玩家选择的三连串.
func NewBulkRunner(rounds int, firstMover, secondMover string) *BulkRunner {
	return &BulkRunner{
		Rounds: rounds,
		penney: func() PenneyRound { return *NewPenneyRound(firstMover, secondMover) },
	}
}

// GetWinRate 跑多轮Penney游戏, 统计secondMover的胜率.
func (b *BulkRunner) GetWinRate() (*float64, error) {
	winCount := 0
	for i := 0; i < b.Rounds; i++ {
		round := b.penney()
		win, err := round.IsWin()
		if err != nil {
			return nil, err
		}
		if *win {
			winCount++
		}
	}
	winRate := float64(winCount) / float64(b.Rounds)
	return &winRate, nil
}
