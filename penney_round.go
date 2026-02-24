package main

import (
	"math/rand"

	pkgerrors "github.com/pkg/errors"
)

func coinFlipper() func() string {
	return func() string {
		if rand.Intn(2) == 0 {
			return "H"
		} else {
			return "T"
		}
	}
}

// PenneyRound 创建一轮Penney游戏, firstMover和secondMover分别是两位玩家选择的三连串, flip是一个函数, 每次调用返回"H"或"T", 模拟抛硬币的结果.
type PenneyRound struct {
	FirstMover  string
	SecondMover string
	flip        func() string
}

// NewPenneyRound 创建一轮Penney游戏, firstMover和secondMover分别是两位玩家选择的三连串.
func NewPenneyRound(firstMover, secondMover string) *PenneyRound {
	return &PenneyRound{
		FirstMover:  firstMover,
		SecondMover: secondMover,
		flip:        coinFlipper(),
	}
}

func validateMover(mover string) error {
	if len(mover) != 3 {
		return pkgerrors.Errorf("mover length: %s", mover)
	}
	for _, char := range mover {
		if char != 'H' && char != 'T' {
			return pkgerrors.Errorf("parse mover: %s", mover)
		}
	}
	return nil
}

// IsWin 判断secondMover是否获胜.
func (p *PenneyRound) IsWin() (*bool, error) {
	if err := validateMover(p.FirstMover); err != nil {
		return nil, err
	}
	if err := validateMover(p.SecondMover); err != nil {
		return nil, err
	}
	if p.FirstMover == p.SecondMover {
		return nil, pkgerrors.Errorf("identical mover: first=%s second=%s", p.FirstMover, p.SecondMover)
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
		case p.FirstMover:
			return ptr(false), nil
		case p.SecondMover:
			return ptr(true), nil
		}
	}
}
