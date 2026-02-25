package main

type WinRateComparison struct {
	ControlGroupRate    float64
	ExperimentGroupRate float64
	deltaRate           *float64
}

func (w WinRateComparison) DeltaRate() float64 {
	if w.deltaRate == nil {
		delta := w.ExperimentGroupRate - w.ControlGroupRate
		w.deltaRate = &delta
	}
	return *w.deltaRate
}
