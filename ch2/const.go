package ch2

import "fmt"

const x int64 = 10
const (
	idKey   = "id"
	nameKey = "name"
)
const z = 20 * 10

func main2() {
	const y = "hello"
	fmt.Println(x)
	fmt.Println(y)
	x = x + 1 // this will not compile!
	y = "bye" // this will not compile!
	fmt.Println(x)
	fmt.Println(y)
}

// Be aware that const in Go is very limited. Constants in Go are a
// way to give names to literals. They can only hold values that the
// compiler can figure out at compile time.

a := 5
b := 10
const z = a + b // this won't compile!

// Here’s what an untyped constant declaration looks like:
const x = 10
//All of the following assignments are legal:
var y int = x
var z float64 = x
var d byte = x

const typedX int = 10 // This is a typed constant declaration. The type of the constant is explicitly specified as int, so it can only be assigned to variables of type int. The following assignment would not compile:
var y float64 = typedX // this won't compile!


// Another Go requirement is that every declared local variable must be read. It is a compile-time error to declare a local variable and to not read its value