package penneys

import (
	"fmt"
	"strings"
	"text/tabwriter"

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

// Experiment 运行整个实验, 包括创建StrategyComparator, 生成实验结果报告. 返回一个WinRateComparison的切片和一个错误切片. 每个WinRateComparison包含一种情况的结果, 每个错误对应一种情况的失败.
func (e *ExperimentRunner) Experiment() ([]WinRateComparison, []error) {
	situations := []string{"HHH", "HHT", "HTH", "THH", "HTT", "THT", "TTH", "TTT"}
	var errs []error
	for _, firstMover := range situations {
		comparator, err := e.comparatorFactory(firstMover)
		if err != nil {
			errs = append(errs, pkgerrors.WithMessagef(err, "create strategy comparator for first mover: %s", firstMover))
			continue
		}
		_, err = comparator.ControlGroup()
		if err != nil {
			errs = append(errs, pkgerrors.WithMessagef(err, "control group for first mover: %s", firstMover))
		}
		result, err := comparator.ExperimentGroup()
		if err != nil {
			errs = append(errs, pkgerrors.WithMessagef(err, "experiment group for first mover: %s", firstMover))
		}
		e.result = append(e.result, result)
	}

	return e.result, errs
}

func FormatResult(result []WinRateComparison) (string, error) {
	if len(result) == 0 {
		return "", pkgerrors.New("no result to format")
	}
	var buf strings.Builder
	w := tabwriter.NewWriter(&buf, 0, 0, 1, ' ', 0)
	_, err := fmt.Fprintf(w, "Index\tFirst Mover\tControl Group\tControl Group Win Rate\tExperiment Group\tExperiment Group Win Rate\tDelta Rate\n")
	if err != nil {
		return "", pkgerrors.Wrapf(err, "printf to tabwriter")
	}
	for i, comparison := range result {
		_, err := fmt.Fprintf(w, "%d\t%s\t%s\t%.4f\t%s\t%.4f\t%.4f\n",
			i+1,
			comparison.FirstMover,
			comparison.ControlGroup,
			comparison.ControlGroupRate,
			comparison.ExperimentGroup,
			comparison.ExperimentGroupRate,
			comparison.DeltaRate())
		if err != nil {
			return "", pkgerrors.Wrapf(err, "printf to tabwriter")
		}
	}
	err = w.Flush()
	if err != nil {
		return "", pkgerrors.Wrapf(err, "flush tabwriter")
	}
	return buf.String(), nil
}
