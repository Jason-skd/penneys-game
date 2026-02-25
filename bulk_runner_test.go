package main

import "testing"

func TestNewBulkRunner(t *testing.T) {
	tests := []struct {
		name        string
		rounds      int
		firstMover  string
		secondMover string
		wantErr     bool
	}{
		{"firstMover无效", 1000, "HH", "HHT", true},
		{"secondMover无效", 1000, "HHH", "HHA", true},
		{"正常输入", 1000, "HHH", "HHT", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBulkRunner(tt.rounds, tt.firstMover, tt.secondMover)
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
		{"正常输入", 1000, "HHH", "HHT", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner, err := NewBulkRunner(tt.round, tt.firstMover, tt.secondMover)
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
