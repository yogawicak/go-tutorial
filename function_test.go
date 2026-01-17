package gotutorial

import (
	"fmt"
	"testing"
)

func TestFunction(t *testing.T) {
	firstName, lastName := getFullName()
	fmt.Printf("First: %v, Last: %v\n", firstName, lastName)

	// if dont want lastname value
	// firstName, _ := getFullName()

	fN, mN, Ln := getCompleteName()
	fmt.Printf("%v, %v, %v\n", fN, mN, Ln)

	fmt.Printf("Total Multiple: %v\n", multipleAll(50, 3, 4, 7, 1, 9))

	// lets say, we had already slice int
	numbers := []int{8, 3, 12, 9, 5, 7}
	fmt.Printf("Total Multiple 2: %v\n", multipleAll(numbers...))

	// function can save in variable
	completeName := getCompleteName
	fmt.Println(completeName())

	//

}

// Multiple Return Value
func getFullName() (string, string) {
	return "Rudy", "Wicaksono"
}

// Named Return Value
func getCompleteName() (fN, mN, Ln string) {
	fN = "Rudy"
	mN = "Udin"
	Ln = "bejo"
	return fN, mN, Ln
}

// Variadic Function
func multipleAll(numbers ...int) int {
	total := 1
	for i, v := range numbers {
		fmt.Printf("index: %v, total now: %v, num: %v\n", i, total, v)
		total *= v
	}
	return total
}

// Anonymous Function
// Recursive Function
// Closure
