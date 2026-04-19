package main

import (
	"fmt"
	"time"
)

type order struct {
	name      string
	price     float64
	quantity  int
	createdAt time.Time
}

func main() {
	// myorder := order{
	// 	name:     "kk",
	// 	price:    100,
	// 	quantity: 50,
	// }
	// myorder.createdAt = time.Now()

	// fmt.Println(myorder)
	myorder := neworder("kk", 100, 50)
	fmt.Println(myorder.price)

	language := struct {
		name string
		age  int
	}{"radha", 20}
	fmt.Println(language)
}

func neworder(name string, price float32, quantity float32) *order {
	myorder := order{
		name:     "kk",
		price:    100,
		quantity: 50,
	}

	return &myorder

}
