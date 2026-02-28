package penneys

import (
	"fmt"
	"testing"
)

func TestDeltaRate(t *testing.T) {
	tests := []struct {
		comparison WinRateComparison
		wantDelta  float64
	}{
		{WinRateComparison{ControlGroupRate: 0.3, ExperimentGroupRate: 0.5}, 0.2},
		{WinRateComparison{ControlGroupRate: 0.5, ExperimentGroupRate: 0.3}, -0.2},
		{WinRateComparison{ControlGroupRate: 0.4, ExperimentGroupRate: 0.4}, 0},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("ControlGroupRate=%f, ExperimentGroupRate=%f", tt.comparison.ControlGroupRate, tt.comparison.ExperimentGroupRate), func(t *testing.T) {
			if got := tt.comparison.DeltaRate(); got != tt.wantDelta {
				t.Errorf("DeltaRate() = %v, want %v", got, tt.wantDelta)
			}
		})
	}
}
