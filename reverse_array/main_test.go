package main

import (
	"slices"
	"testing"
)

func TestReverseArray1(t *testing.T) {

	t.Run("reverse array 1", func(t *testing.T) {

		arr := [6]int{1, 4, 3, 2, 6, 5}
		expected := [6]int{5, 6, 2, 3, 4, 1}

		result := ReverseArray1(arr[:])
		if !slices.Equal(result, expected[:]) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})

	t.Run("reverse array 2", func(t *testing.T) {

		arr := [6]int{1, 4, 3, 2, 6, 5}
		expected := [6]int{5, 6, 2, 3, 4, 1}

		result := ReverseArray2(arr[:])
		if !slices.Equal(result, expected[:]) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
}

func TestReverseArray2(t *testing.T) {

	t.Run("reverse array 1", func(t *testing.T) {
		arr := [3]int{4, 5, 2}
		expected := [3]int{2, 5, 4}

		result := ReverseArray1(arr[:])
		if !slices.Equal(result, expected[:]) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})

	t.Run("reverse array 2", func(t *testing.T) {
		arr := [3]int{4, 5, 2}
		expected := [3]int{2, 5, 4}

		result := ReverseArray2(arr[:])
		if !slices.Equal(result, expected[:]) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
}

func TestReverseArray3(t *testing.T) {

	t.Run("reverse array 1", func(t *testing.T) {
		arr := [1]int{1}
		expected := [1]int{1}

		result := ReverseArray1(arr[:])
		if !slices.Equal(result, expected[:]) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
	t.Run("reverse array 2", func(t *testing.T) {
		arr := [1]int{1}
		expected := [1]int{1}

		result := ReverseArray1(arr[:])
		if !slices.Equal(result, expected[:]) {
			t.Errorf("expected: %v, result: %v", expected, result)
		}
	})
}
