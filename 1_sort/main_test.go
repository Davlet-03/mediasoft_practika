package main

import (
	"reflect"
	"testing"
)

func TestBubbleSort(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "обычная сортировка",
			input: []int{5, 2, 8, 1, 3},
			want:  []int{1, 2, 3, 5, 8},
		},
		{
			name:  "отрицательные числа",
			input: []int{-5, 3, -1, 0},
			want:  []int{-5, -1, 0, 3},
		},
		{
			name:  "уже отсортированный массив",
			input: []int{1, 2, 3, 4},
			want:  []int{1, 2, 3, 4},
		},
		{
			name:  "обратный порядок",
			input: []int{5, 4, 3, 2, 1},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "пустой массив",
			input: []int{},
			want:  []int{},
		},
		{
			name:  "один элемент",
			input: []int{7},
			want:  []int{7},
		},
		{
			name:  "повторяющиеся числа",
			input: []int{3, 1, 3, 2, 1},
			want:  []int{1, 1, 2, 3, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := make([]int, len(tt.input))
			copy(got, tt.input)
			bubbleSort(got)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("bubbleSort() = %v, want %v", got, tt.want)
			}
		})
	}
}
