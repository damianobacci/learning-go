package ch2

var x int = 10
var y = 10
var z int

var a, b int = 1, 2
var c, d int
var e, f = 10, "Hello"

var (
	d1     int
	d2         = 20
	d3     int = 30
	d4, d5     = 40, "World"
	d6, d7 string
)

var s1 = 10 // You should rarely declare variables outside of functions, in what’s called the package block

func main() {
	s2 := 20         // Short variable declaration, only allowed inside functions
	s3, s2 := 30, 40 // Reassigning s1, which is already declared at the package level, you can do that with :=, as long as there is at least one new variable being declared
	println(s1, s2, s3)
}

// Avoid :=

// When initializing a variable to its zero value, use var x int

// Because := allows you to assign to both new and existing
// variables, it sometimes creates new variables when you think
// you are reusing existing ones (see “Shadowing Variables” for
// details). In those situations, explicitly declare all your new
// variables with var to make it clear which variables are new,
// and then use the assignment operator ( = ) to assign values to
// both new and old variables.
