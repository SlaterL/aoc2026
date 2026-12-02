package main

import "testing"

func Test_getDist(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		cur  rune
		tar  rune
		want int
	}{
		{
			name: "jump to same",
			cur:  'r',
			tar:  'r',
			want: 6,
		},
		{
			name: "normal jump",
			cur:  'r',
			tar:  'y',
			want: 2,
		},
		{
			name: "wrapping jump",
			cur:  'o',
			tar:  'r',
			want: 5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDist(tt.cur, tt.tar)
			if got != tt.want {
				t.Errorf("getDist() = %v, want %v", got, tt.want)
			}
		})
	}
}
func Test_part2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		data string
		want int
	}{
		{
			name: "given1",
			data: "rybryb",
			want: 32,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.data)
			if got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part1(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		data string
		want int
	}{
		{
			name: "given1",
			data: "obbvb",
			want: 16,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.data)
			if got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}
