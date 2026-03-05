package penneys

import (
	"math/rand"

	pkgerrors "github.com/pkg/errors"
)

// PenneyRound 创建一轮Penney游戏, firstMover和secondMover分别是两位玩家选择的三连串, flip是一个函数, 每次调用返回"H"或"T", 模拟抛硬币的结果.
type PenneyRound struct {
	firstMover  string
	secondMover string
	flip        func() string
}

// NewPenneyRound 创建一轮Penney游戏, firstMover和secondMover分别是两位玩家选择的三连串.
func NewPenneyRound(firstMover, secondMover string) (*PenneyRound, error) {
	if err := validateMover(firstMover); err != nil {
		return nil, err
	}
	if err := validateMover(secondMover); err != nil {
		return nil, err
	}
	return &PenneyRound{
		firstMover:  firstMover,
		secondMover: secondMover,
		flip:        coinFlipper(),
	}, nil
}

// IsWin 判断secondMover是否获胜.
func (p *PenneyRound) IsWin() (bool, error) {
	if p.firstMover == p.secondMover {
		return false, pkgerrors.Errorf("identical mover: first=%s second=%s", p.firstMover, p.secondMover)
	}

	window := ""
	for {
		window += p.flip()
		if len(window) < 3 {
			continue
		} else if len(window) > 3 {
			window = window[1:]
		}

		switch window {
		case p.firstMover:
			return false, nil
		case p.secondMover:
			return true, nil
		}
	}
}

func validateMover(mover string) error {
	if len(mover) != 3 {
		return pkgerrors.Errorf("mover length: %d", len(mover))
	}
	for _, char := range mover {
		if char != 'H' && char != 'T' {
			return pkgerrors.Errorf("parse mover: %s", mover)
		}
	}
	return nil
}

func coinFlipper() func() string {
	return func() string {
		if rand.Intn(2) == 0 {
			return "H"
		} else {
			return "T"
		}
	}
}
