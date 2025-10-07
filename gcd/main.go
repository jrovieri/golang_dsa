package main

import "fmt"

func main() {

	fmt.Println(GCDEuclidianRecursive(12, 15))
	fmt.Println(GCDEuclidianRecursive(2, 8))
	fmt.Println(GCDEuclidianRecursive(4, 6))

	// fmt.Println(Lcm(4, 6))
	// fmt.Println(Lcm(12, 15))
	// fmt.Println(Lcm(2, 8))
	// fmt.Println(Lcm(3, 7))

	// fmt.Println(IsPrimeNaive(65))
	// fmt.Println(IsPrimeNaive(37))

	// fmt.Println(IsPrime(65))
	// fmt.Println(IsPrime(37))
	//fmt.Println((8 / 3) % 2)
}

func GCDNaive(x, y int64) int64 {

	ans := min(x, y)
	for ans > 1 {
		if x%ans == 0 && y%ans == 0 {
			break
		}
		ans--
	}
	return ans
}

func GCDEuclidian(x, y int64) int64 {

	for x != y {
		if x > y {
			x = x - y
		} else {
			y = y - x
		}
	}
	return x
}

func GCDEuclidianRecursive(x, y int64) int64 {

	if y == 0 {
		return x
	}
	return GCDEuclidianRecursive(y, x%y)
}

func LcmNaive(x, y int64) int64 {

	ans := max(x, y)

	for {
		if ans%x == 0 && ans%y == 0 {
			return ans
		}
		ans++
	}
}

func Lcm(x, y int64) int64 {
	gcd := GCDEuclidianRecursive(x, y)
	return (x * y) / gcd
}

func IsPrimeNaive(n int64) bool {

	if n == 1 {
		return false
	}

	var c int64 = 2
	for c < n {
		if n%c == 0 {
			return false
		}
		c++
		fmt.Println(c)
	}
	return true
}

func IsPrime(n int64) bool {

	if n == 1 {
		return false
	}

	if n == 2 || n == 3 {
		return true
	}

	if n%2 == 0 || n%3 == 0 {
		return false
	}

	var c int64 = 5
	for c*c <= n {
		if n%c == 0 || n%(c+2) == 0 {
			return false
		}
		c += 6
		fmt.Println(c)
	}
	return true
}
