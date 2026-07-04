package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	add(a)
	fmt.Println("outside:", a)
}

func add(s []int) {
	s = append(s, 4)
	fmt.Println("inside:", s)
}
