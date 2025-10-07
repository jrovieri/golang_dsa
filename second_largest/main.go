package main

// Given an array of positive integers arr[], return the second largest element
// from the array. If the second largest element doesn't exist then return -1.
func GetSecondLargest(arr []int) int {

	if len(arr) < 2 {
		return -1
	}

	firstNum := -1
	secondNum := -1

	for _, num := range arr {
		if num > firstNum {
			secondNum = firstNum
			firstNum = num
		} else if num > secondNum && num != firstNum {
			secondNum = num
		}
	}
	return secondNum
}
