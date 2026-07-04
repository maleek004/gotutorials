package main

import "fmt"

func countDown(n int) {
	if n == 0 {
		return
	}
	fmt.Println(n)
	countDown(n - 1)
}

//normal recursion (e stil dey do too much sef)
func f(n int) int {
	if n == 0 {
		return 0
	}
	fmt.Println(n)
	return 1 + f(n-1)
}

// tail recursion
func tail(n int, acc int) int {
	if n == 0 {
		return acc
	}
	return tail(n-1, acc+1) // LAST operation
}

func main() {
	countDown(10)
	f(10)
}
