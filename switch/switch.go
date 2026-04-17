package main

import (
	"fmt"
	"time"
)

func main() {
	i := 5

	switch i {
	case 1:
		fmt.Println("i is 1")
	case 2:
		fmt.Println("i is 2")
	default:
		fmt.Println("i is not 1 or 2")
	}

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	}
	// interface is used to hold any type of value and we can use type switch to determine the type of value stored in the interface
	who := func(i interface{}) {
		switch i := i.(type) {
		case int:
			fmt.Println("i is an int")
		case string:
			fmt.Println("i is a string")
		default:
			fmt.Printf("i is of type %T\n", i)
		}
	}

	who(5)
	who("hello")
}
