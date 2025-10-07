package main

import "testing"

func TestGetSecondLargest1(t *testing.T) {

	var arr = [6]int{12, 35, 1, 10, 34, 1}
	var expected = 34

	result := GetSecondLargest(arr[:])
	if expected != result {
		t.Errorf("expected: %d, result: %d", expected, result)
	}
}

func TestGetSecondLargest2(t *testing.T) {

	var arr = [3]int{10, 5, 10}
	var expected = 5

	result := GetSecondLargest(arr[:])
	if expected != result {
		t.Errorf("expected: %d, result: %d", expected, result)
	}
}

func TestGetSecondLargest3(t *testing.T) {

	var arr = [3]int{10, 10, 10}
	var expected = -1

	result := GetSecondLargest(arr[:])
	if expected != result {
		t.Errorf("expected: %d, result: %d", expected, result)
	}
}
