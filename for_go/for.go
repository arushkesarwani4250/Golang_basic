package main

import "fmt"

func main() {
	// for is the only loop in go and it can be used in three ways
	// 1. for init; condition; post
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// for {
	// 	fmt.Println("infinite loop")
	// }

	for i := range 10 {
		fmt.Println(i)
	}

}
