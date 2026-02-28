package penneys

import pkgerrors "github.com/pkg/errors"

// StrategyComparator 用于比较两种策略的胜率差异
type StrategyComparator struct {
	firstMover  string
	bulkFactory func(secondMover string) (*BulkRunner, error)
}

// NewStrategyComparator 创建一个新的StrategyComparator, firstMover是第一位玩家的策略, rounds是每种情况要跑的轮数.
func NewStrategyComparator(firstMover string, rounds int) (*StrategyComparator, error) {
	if err := validateMover(firstMover); err != nil {
		return nil, err
	}
	return &StrategyComparator{
		firstMover: firstMover,
		bulkFactory: func(secondMover string) (*BulkRunner, error) {
			return NewBulkRunner(secondMover, firstMover, rounds)
		},
	}, nil
}

// CompareResult 比较两种策略的胜率. 返回一个WinRateComparison, 包含控制组胜率、实验组胜率和它们的差异.
func (s *StrategyComparator) CompareResult() (WinRateComparison, error) {
	cGroupStrategy, eGroupStrategy, err := produceStrategy(s.firstMover)
	if err != nil {
		return WinRateComparison{}, err
	}

	cGroupRate, err := s.strategyToWinRate(cGroupStrategy)
	if err != nil {
		return WinRateComparison{}, pkgerrors.WithMessagef(err, "control group")
	}
	eGroupRate, err := s.strategyToWinRate(eGroupStrategy)
	if err != nil {
		return WinRateComparison{}, pkgerrors.WithMessagef(err, "experiment group")
	}

	return WinRateComparison{
		FirstMover:          s.firstMover,
		ControlGroup:        cGroupStrategy,
		ControlGroupRate:    cGroupRate,
		ExperimentGroup:     eGroupStrategy,
		ExperimentGroupRate: eGroupRate,
	}, nil
}

func (s *StrategyComparator) strategyToWinRate(strategy string) (float64, error) {
	runner, err := s.bulkFactory(strategy)
	if err != nil {
		return 0, pkgerrors.WithMessagef(err, "create bulk runner for strategy: %s", strategy)
	}
	winRate, err := runner.GetWinRate()
	if err != nil {
		return 0, pkgerrors.WithMessagef(err, "get win rate for strategy: %s", strategy)
	}
	return winRate, nil
}

func produceStrategy(firstMover string) (string, string, error) {
	if err := validateMover(firstMover); err != nil {
		return "", "", err
	}
	cGroupCoin0, err := invertCoin(firstMover[1:2])
	if err != nil {
		return "", "", err
	}
	cGroupStrategy := cGroupCoin0 + firstMover[:2]
	eGroupStrategy := firstMover[1:2] + firstMover[:2]
	return cGroupStrategy, eGroupStrategy, nil
}

func invertCoin(origin string) (string, error) {
	if origin == "H" {
		return "T", nil
	}
	if origin == "T" {
		return "H", nil
	}
	return "", pkgerrors.Errorf("invert beyond H or T: %s", origin)
}
