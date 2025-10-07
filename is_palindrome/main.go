package main

import "fmt"

func main() {

	// 78987 8668 8 21 367
	n := string("367")

	left := 0
	right := len(n) - 1

	isPalindrome := true

	for left < right {

		if n[left] != n[right] {
			isPalindrome = false
			break
		}
		left++
		right--
	}
	fmt.Println(isPalindrome)
}
