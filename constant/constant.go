package main

import "fmt"

// BY SHORT HAND := constant can not be declared using short hand operator out side of the function body

func main() {
	const a int = 10
	println(a)

	const (
		port = 5000
		host = "localhost"
	)

	fmt.Println(port, host)

}
