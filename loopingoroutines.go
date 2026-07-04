package main

import (
	"fmt"
	"time"
)

// the right way to use loop vraiables with goroutnes
func main() {
	for i := 0; i < 3; i++ {
		go func(i int) {
			fmt.Println("routine:", i)
		}(i)
		fmt.Println("normal:", i)
	}

	time.Sleep(2 * time.Second)
}
