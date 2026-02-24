package main

import "testing"

func TestValidateMover(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"输入过短", "HH", true},
		{"输入过长", "HHHH", true},

		{"包含非法字符", "HHA", true},

		{"有效输入", "HHH", false},
		{"有效输入", "HHT", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMover(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateMover(%s) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestIsWin(t *testing.T) {
	tests := []struct {
		name        string
		firstMover  string
		secondMover string
		flip        func() string
		wantErr     bool
		wantWin     *bool
	}{
		{"binding成功", "HH", "HHT", func() string { return "H" }, true, nil},
		{"相等快速返回", "HHH", "HHH", func() string { return "H" }, true, nil},

		{"firstMover获胜", "HHH", "HHT", fakeFlipper([]string{"H", "H", "H"}), false, ptr(false)},
		{"secondMover获胜", "HHH", "HHT", fakeFlipper([]string{"H", "H", "T"}), false, ptr(true)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			round := &PenneyRound{
				FirstMover:  tt.firstMover,
				SecondMover: tt.secondMover,
				flip:        tt.flip,
			}
			gotWin, err := round.IsWin()
			if (err != nil) != tt.wantErr {
				t.Errorf("IsWin() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotWin != nil && tt.wantWin != nil && *gotWin != *tt.wantWin {
				t.Errorf("IsWin() gotWin = %v, want %v", *gotWin, *tt.wantWin)
			}
		})
	}
}

func fakeFlipper(sequence []string) func() string {
	index := 0
	return func() string {
		if index >= len(sequence) {
			index = 0
		}
		result := sequence[index]
		index++
		return result
	}
}
