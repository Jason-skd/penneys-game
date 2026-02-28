package penneys

import "testing"

func TestNewBulkRunner(t *testing.T) {
	tests := []struct {
		name        string
		firstMover  string
		secondMover string
		rounds      int
		wantErr     bool
	}{
		{"firstMover无效", "HHH", "HH", 1000, true},
		{"secondMover无效", "HHH", "HHA", 1000, true},

		{"有效输入", "HHH", "HHT", 1000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBulkRunner(tt.firstMover, tt.secondMover, tt.rounds)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewBulkRunner(%d, %s, %s) error = %v, wantErr %v", tt.rounds, tt.firstMover, tt.secondMover, err, tt.wantErr)
			}
		})
	}
}

func TestGetWinRate(t *testing.T) {
	tests := []struct {
		name        string
		round       int
		firstMover  string
		secondMover string
		wantErr     bool
	}{
		{"有效输入", 1000, "HHH", "HHT", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner, err := NewBulkRunner(tt.firstMover, tt.secondMover, tt.round)
			if err != nil {
				t.Fatalf("NewBulkRunner error = %v", err)
			}
			_, err = runner.GetWinRate()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetWinRate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
