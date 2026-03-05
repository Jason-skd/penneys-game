package penneys

import "testing"

func TestNewStrategyComparator(t *testing.T) {
	tests := []struct {
		name       string
		firstMover string
		rounds     int
		wantErr    bool
	}{
		{"firstMover无效", "HH", 1000, true},

		{"有效输入", "HTH", 1000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewStrategyComparator(tt.firstMover, tt.rounds)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStrategyComparator(%d, %s) error = %v, wantErr %v", tt.rounds, tt.firstMover, err, tt.wantErr)
			}
		})
	}
}

func TestCompareResult(t *testing.T) {
	tests := []struct {
		name          string
		firstMover    string
		rounds        int
		cGroupWantErr bool
		eGroupWantErr bool
	}{
		{"有效输入", "HTH", 1000, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comparator, err := NewStrategyComparator(tt.firstMover, tt.rounds)
			if err != nil {
				t.Fatalf("NewStrategyComparator error = %v", err)
			}
			_, err = comparator.ControlGroup()
			if (err != nil) != tt.cGroupWantErr {
				t.Errorf("ControlGroup() error = %v, wantErr %v", err, tt.cGroupWantErr)
			}
			_, err = comparator.ExperimentGroup()
			if (err != nil) != tt.eGroupWantErr {
				t.Errorf("ExperimentGroup() error = %v, wantErr %v", err, tt.eGroupWantErr)
			}
		})
	}
}

func TestStrategyToWinRate(t *testing.T) {
	const rounds = 1000
	const firstMover = "HHH"

	tests := []struct {
		name     string
		strategy string
		wantErr  bool
	}{
		{"有效输入", "TTT", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comparator, err := NewStrategyComparator(firstMover, rounds)
			if err != nil {
				t.Fatalf("NewStrategyComparator error = %v", err)
			}
			_, err = comparator.strategyToWinRate(tt.strategy)
			if (err != nil) != tt.wantErr {
				t.Errorf("StrategyToWinRate(%s) error = %v, wantErr %v", tt.strategy, err, tt.wantErr)
			}
		})
	}
}

func TestProduceStrategy(t *testing.T) {
	tests := []struct {
		name       string
		firstMover string
		wantErr    bool
		wantCGroup string
		wantEGroup string
	}{
		{"binding失败", "HH", true, "", ""},
		{"invert失败", "HAH", true, "", ""},

		{"有效输入", "THT", false, "TTH", "HTH"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comparator := StrategyComparator{
				firstMover: tt.firstMover,
			}
			cGroup, eGroup, err := comparator.produceStrategy()
			if (err != nil) != tt.wantErr {
				t.Errorf("produceStrategy(%s) error = %v, wantErr %v", tt.firstMover, err, tt.wantErr)
			}
			if !tt.wantErr && (cGroup != tt.wantCGroup || eGroup != tt.wantEGroup) {
				t.Errorf("produceStrategy(%s) = (cGroup: %s, eGroup: %s), want (cGroup: %s, eGroup: %s)", tt.firstMover, cGroup, eGroup, tt.wantCGroup, tt.wantEGroup)
			}
		})
	}
}

func TestInvertCoin(t *testing.T) {
	tests := []struct {
		name    string
		origin  string
		wantErr bool
		want    string
	}{
		{"非法字符", "A", true, ""},
		{"空字符", "", true, ""},

		{"H", "H", false, "T"},
		{"T", "T", false, "H"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := invertCoin(tt.origin)
			if (err != nil) != tt.wantErr {
				t.Errorf("invertCoin(%s) error = %v, wantErr %v", tt.origin, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("invertCoin(%s) = %s, want %s", tt.origin, got, tt.want)
			}
		})
	}
}
