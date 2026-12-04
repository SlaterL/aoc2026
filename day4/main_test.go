package main

import "testing"

func Test_part1(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		lines []string
		want  int
	}{
		{
			name: "given",
			lines: []string{
				"rgbrgbrgbr",
				"?rv",
				"o??v???y",
				"??bg?v??",
				"??b?????",
				"???",
			},
			want: 16,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.lines)
			if got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_window(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		line string
		want int
	}{
		{
			name: "1",
			line: "ror",
			want: 2,
		},
		{
			name: "1",
			line: "b??v",
			want: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := window(tt.line)
			if got != tt.want {
				t.Errorf("window() = %v, want %v", got, tt.want)
			}
		})
	}
}
