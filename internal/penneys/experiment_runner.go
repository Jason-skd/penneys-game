package penneys

import (
	"fmt"

	pkgerrors "github.com/pkg/errors"
)

// ExperimentRunner 负责运行整个实验, 包括创建StrategyComparator, 生成实验结果报告.
type ExperimentRunner struct {
	comparatorFactory func(firstMover string) (*StrategyComparator, error)
	result            []WinRateComparison
}

// NewExperimentRunner 创建一个ExperimentRunner, rounds是每种情况要跑的轮数.
func NewExperimentRunner(rounds int) *ExperimentRunner {
	return &ExperimentRunner{
		comparatorFactory: func(firstMover string) (*StrategyComparator, error) {
			return NewStrategyComparator(firstMover, rounds)
		},
	}
}

func (e *ExperimentRunner) Experiment() ([]WinRateComparison, error) {
	situations := []string{"HHT", "HTH", "THH", "HTT", "THT", "TTH"}
	for _, firstMover := range situations {
		comparator, err := e.comparatorFactory(firstMover)
		if err != nil {
			return nil, pkgerrors.WithMessagef(err, "create strategy comparator for first mover: %s", firstMover)
		}

		comparison, err := comparator.CompareResult()
		if err != nil {
			return nil, pkgerrors.WithMessagef(err, "compare: %s", firstMover)
		}
		e.result = append(e.result, comparison)
	}

	return e.result, nil
}

func (e *ExperimentRunner) FormatResult() (string, error) {
	if len(e.result) == 0 {
		return "", pkgerrors.New("no result to format")
	}
	output := "Index\tFirst Mover\tControl Group\tControl Group Win Rate\tExperiment Group\tExperiment Group Win Rate\tDelta Rate\n"
	for i, comparison := range e.result {
		output += fmt.Sprintf("%d\t%s\t%s\t%.4f\t%s\t%.4f\t%.4f\n",
			i+1,
			comparison.FirstMover,
			comparison.ControlGroup,
			comparison.ControlGroupRate,
			comparison.ExperimentGroup,
			comparison.ExperimentGroupRate,
			comparison.DeltaRate())
	}
	return output, nil
}
