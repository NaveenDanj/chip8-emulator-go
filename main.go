package main

import (
	"fmt"
)

func main() {
	var counter int = 0

	go runner()

	for {
		fmt.Printf("Counter value is %d \n", counter)
		counter++

		if counter > 10000 {
			counter = 0
		}
	}
}

func runner() {
	for {
		fmt.Println("This line will never run!!")
	}
}
