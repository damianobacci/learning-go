package ch2

import "fmt"

// to run on the Go Playground

func exercises() {
	var i int = 20
	var f float64

	f = float64(i)
	fmt.Println(i, f)

	const value = 10
	i = value
	f = value
	fmt.Println(i, f)

	var b byte
	var small int32
	var bigI uint64

	b = 255 + 1
	small = 2147483647 + 1
	bigI = 18446744073709551615 + 1

	fmt.Println(b, small, bigI)
}
