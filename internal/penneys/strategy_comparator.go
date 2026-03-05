package penneys

import pkgerrors "github.com/pkg/errors"

// StrategyComparator 用于比较两种策略的胜率差异
type StrategyComparator struct {
	firstMover     string
	bulkFactory    func(secondMover string) (*BulkRunner, error)
	cGroupStrategy string
	eGroupStrategy string
	comparision    WinRateComparison
}

// NewStrategyComparator 创建一个新的StrategyComparator, firstMover是第一位玩家的策略, rounds是每种情况要跑的轮数.
func NewStrategyComparator(firstMover string, rounds int) (*StrategyComparator, error) {
	if err := validateMover(firstMover); err != nil {
		return nil, err
	}
	return &StrategyComparator{
		firstMover: firstMover,
		bulkFactory: func(secondMover string) (*BulkRunner, error) {
			return NewBulkRunner(firstMover, secondMover, rounds)
		},
	}, nil
}

// ControlGroup 计算控制组的胜率, 并返回一个WinRateComparison, 包含第一位玩家的策略, 控制组的策略, 和控制组的胜率. 如果计算过程中发生错误, 返回一个错误.
func (s *StrategyComparator) ControlGroup() (WinRateComparison, error) {
	if s.cGroupStrategy == "" || s.eGroupStrategy == "" {
		_, _, err := s.produceStrategy()
		if err != nil {
			s.comparision = WinRateComparison{
				FirstMover:      s.firstMover,
				ControlGroup:    "",
				ExperimentGroup: "",
			}
			return s.comparision, err
		}
	}

	cGroupRate, err := s.strategyToWinRate(s.cGroupStrategy)
	if err != nil {
		s.comparision = WinRateComparison{
			FirstMover:      s.firstMover,
			ControlGroup:    s.cGroupStrategy,
			ExperimentGroup: s.eGroupStrategy,
		}
		return s.comparision, pkgerrors.WithMessagef(err, "control group")
	}

	eGroup := s.comparision.ExperimentGroup
	eGroupRate := s.comparision.ExperimentGroupRate
	s.comparision = WinRateComparison{
		FirstMover:          s.firstMover,
		ControlGroup:        s.cGroupStrategy,
		ControlGroupRate:    cGroupRate,
		ExperimentGroup:     eGroup,
		ExperimentGroupRate: eGroupRate,
	}
	return s.comparision, nil
}

func (s *StrategyComparator) ExperimentGroup() (WinRateComparison, error) {
	if s.cGroupStrategy == "" || s.eGroupStrategy == "" {
		_, _, err := s.produceStrategy()
		if err != nil {
			s.comparision = WinRateComparison{
				FirstMover:          s.firstMover,
				ControlGroup:        "",
				ControlGroupRate:    0,
				ExperimentGroup:     "",
				ExperimentGroupRate: 0,
			}
			return s.comparision, err
		}
	}

	eGroupRate, err := s.strategyToWinRate(s.eGroupStrategy)
	if err != nil {
		s.comparision = WinRateComparison{
			FirstMover:          s.firstMover,
			ControlGroup:        s.cGroupStrategy,
			ControlGroupRate:    s.comparision.ControlGroupRate,
			ExperimentGroup:     s.eGroupStrategy,
			ExperimentGroupRate: 0,
		}
		return s.comparision, pkgerrors.WithMessagef(err, "experiment group")
	}

	cGroup := s.comparision.ControlGroup
	cGroupRate := s.comparision.ControlGroupRate
	s.comparision = WinRateComparison{
		FirstMover:          s.firstMover,
		ControlGroup:        cGroup,
		ControlGroupRate:    cGroupRate,
		ExperimentGroup:     s.eGroupStrategy,
		ExperimentGroupRate: eGroupRate,
	}
	return s.comparision, nil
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

func (s *StrategyComparator) produceStrategy() (string, string, error) {
	if err := validateMover(s.firstMover); err != nil {
		return "", "", err
	}
	cGroupCoin0, err := invertCoin(s.firstMover[1:2])
	if err != nil {
		return "", "", err
	}
	cGroupStrategy := cGroupCoin0 + s.firstMover[:2]
	eGroupStrategy := s.firstMover[1:2] + s.firstMover[:2]
	s.cGroupStrategy = cGroupStrategy
	s.eGroupStrategy = eGroupStrategy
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
