package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"zero size", 0, 0},
		{"negative size", -1, 0},
		{"positive size", 100, 100},
		{"large size", 10000, 10000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements() length = %v, want %v", len(got), tt.want)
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
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"negative numbers", []int{-5, -1, -10, -3}, -1},
		{"all same", []int{7, 7, 7, 7}, 7},
		{"max at start", []int{100, 50, 25, 10}, 100},
		{"max at end", []int{10, 25, 50, 100}, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %v, want %v", got, tt.want)
			}
		})
	}
}
