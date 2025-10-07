package main

// You are given an array of integers arr[]. You have to reverse the given array.
func ReverseArray1(arr []int) []int {

	left := 0
	right := len(arr) - 1

	for {
		if right < left {
			break
		}
		arr[left], arr[right] = arr[right], arr[left]

		left++
		right--
	}
	return arr
}

func ReverseArray2(arr []int) []int {

	n := len(arr)

	for i := range n / 2 {
		temp := arr[i]
		arr[i] = arr[n-i-1]
		arr[n-i-1] = temp
	}
	return arr
}
