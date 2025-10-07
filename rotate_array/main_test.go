package main

import (
	"slices"
	"testing"
)

func TestRotateArray1(t *testing.T) {

	t.Run("rotate array 1", func(t *testing.T) {
		arr := [5]int{1, 2, 3, 4, 5}
		expected := [5]int{3, 4, 5, 1, 2}

		result := RotateArray1(arr[:], 2)
		if !slices.Equal(expected[:], result) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})

	t.Run("rotate array 2", func(t *testing.T) {
		arr := [5]int{1, 2, 3, 4, 5}
		expected := [5]int{3, 4, 5, 1, 2}

		result := RotateArray1(arr[:], 2)
		if !slices.Equal(expected[:], result) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
}

func TestRotateArray2(t *testing.T) {

	t.Run("rotate array 1", func(t *testing.T) {
		arr := [10]int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20}
		expected := [10]int{8, 10, 12, 14, 16, 18, 20, 2, 4, 6}

		result := RotateArray1(arr[:], 3)
		if !slices.Equal(expected[:], result) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})

	t.Run("rotate array 2", func(t *testing.T) {
		arr := [10]int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20}
		expected := [10]int{8, 10, 12, 14, 16, 18, 20, 2, 4, 6}

		result := RotateArray1(arr[:], 3)
		if !slices.Equal(expected[:], result) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
}

func TestRotateArray3(t *testing.T) {

	t.Run("rotate array 1", func(t *testing.T) {
		arr := [4]int{7, 3, 9, 1}
		expected := [4]int{3, 9, 1, 7}

		result := RotateArray1(arr[:], 1)
		if !slices.Equal(expected[:], result) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})

	t.Run("rotate array 2", func(t *testing.T) {
		arr := [4]int{7, 3, 9, 1}
		expected := [4]int{3, 9, 1, 7}

		result := RotateArray1(arr[:], 1)
		if !slices.Equal(expected[:], result) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
}
