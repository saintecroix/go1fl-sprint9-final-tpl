package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"zero size", 0, 0},
		{"negative size", -5, 0},
		{"one element", 1, 1},
		{"regular size", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if got == nil {
				t.Fatal("expected non-nil slice")
			}
			if len(got) != tt.want {
				t.Fatalf("len = %d, want %d", len(got), tt.want)
			}
			for _, v := range got {
				if v <= 0 {
					t.Fatalf("element %d is not positive", v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{7}, 7},
		{"max at start", []int{9, 2, 3}, 9},
		{"max at end", []int{1, 2, 10}, 10},
		{"max in middle", []int{1, 15, 3}, 15},
		{"all equal", []int{4, 4, 4}, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	data := generateRandomElements(1003)
	data[len(data)-1] = 2_000_000_000

	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"single element", []int{5}, 5},
		{"less than chunks", []int{3, 8, 1}, 8},
		{"not divisible by chunks", data, 2_000_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
