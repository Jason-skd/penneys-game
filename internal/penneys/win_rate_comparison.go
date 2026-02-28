package penneys

// WinRateComparison 用于存储两种策略的胜率比较结果, 包括控制组胜率、实验组胜率和它们的差异.
type WinRateComparison struct {
	FirstMover          string
	ControlGroup        string
	ControlGroupRate    float64
	ExperimentGroup     string
	ExperimentGroupRate float64
	deltaRate           *float64
}

// DeltaRate 计算并返回实验组胜率与控制组胜率的差异, 实验组 - 对照组.
func (w WinRateComparison) DeltaRate() float64 {
	if w.deltaRate == nil {
		delta := w.ExperimentGroupRate - w.ControlGroupRate
		w.deltaRate = &delta
	}
	return *w.deltaRate
}
