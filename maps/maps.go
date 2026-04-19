package main

import (
	"fmt"
	"maps"
)

func main() {
	// map is like dictionary

	// // basic way to create map
	// var a = map[string]int{
	// 	"one":   1,
	// 	"two":   2,
	// 	"three": 3,
	// }

	// fmt.Println(a)
	// fmt.Println(a["two"])

	// second way to create map
	b := make(map[string]string)
	b["Name"] = "Radha"
	b["age"] = "20"
	fmt.Println(b)

	//delete an element from map
	delete(b, "age")
	fmt.Println(b)

	//clear all the elements from map
	clear(b)
	fmt.Println(b)

	c := make(map[string]string)
	c["name"] = "radha"

	fmt.Println(maps.Equal(b, c))

}
