package main

import "fmt"

func main() {
	first := make(chan int)
	go func() {
		first <- 42
	}()
	fmt.Println(<-first)

	snapshot := []int{42, 7, 0, 18, 23, 51}
	ids := make(chan int)
	go func() {
		for _, id := range snapshot {
			ids <- id
		}
	}()
	for i := range snapshot {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-ids)
	}
	fmt.Println()
}
