package main

// Given an array arr[]. Rotate the array to the left (counter-clockwise
// direction) by d steps, where d is a positive integer. Do the mentioned
// change in the array in place.
func RotateArray1(arr []int, d int) []int {

	n := len(arr)

	// Handle the case where d > size of array
	d %= n

	// Calculate the number of cycles in the rotation
	cycles := gcd(n, d)
	for i := range cycles {

		// Start element of the current cycle
		startE := arr[i]

		// Start index of the current cycle
		currIdx := i

		// Rotate elements until reach the start of the cycle
		for {
			nextIdx := (currIdx + d) % n
			if nextIdx == i {
				break
			}
			// Update the next index with the current element
			arr[currIdx] = arr[nextIdx]
			currIdx = nextIdx
		}
		// Copy the start element of the current cycle
		// at the last index of the cycle
		arr[currIdx] = startE
	}
	return arr
}

func RotateArray2(arr []int, d int) []int {

	n := len(arr)

	// Handle the case where d > size of array
	d %= n

	arr = reverse(arr, 0, d-1)
	arr = reverse(arr, d, n-1)
	arr = reverse(arr, 0, n-1)

	return arr
}

func reverse(arr []int, start, end int) []int {
	for {
		if start > end {
			break
		}
		arr[start], arr[end] = arr[end], arr[start]
		start++
		end--
	}
	return arr
}

// Greatest common divisor
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
