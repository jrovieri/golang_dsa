package main

import "testing"

func TestGCD_1(t *testing.T) {

	var expected int64 = 3

	t.Run("GCD Naive: 12,15", func(t *testing.T) {

		result := GCDNaive(12, 15)
		if expected != result {
			t.Errorf("expected: %d, result: %d", expected, result)
		}
	})

	t.Run("GCD Euclidian: 12,15", func(t *testing.T) {

		result := GCDEuclidian(12, 15)
		if expected != result {
			t.Errorf("expected: %d, result: %d", expected, result)
		}
	})

	t.Run("GCD Euclidian Recursive: 12,15", func(t *testing.T) {

		result := GCDEuclidianRecursive(12, 15)
		if expected != result {
			t.Errorf("expected: %d, result: %d", expected, result)
		}
	})
}
