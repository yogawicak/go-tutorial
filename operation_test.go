package gotutorial

import (
	"fmt"
	"testing"
)

func TestMathOperation(t *testing.T) {
	var a = 10

	// augmented assignments
	a += 10
	fmt.Println(a)

	// unary operator
	a++
	fmt.Println(a)
}

func TestComparisonOperation(t *testing.T) {
	var name1 = "yoga"
	var name2 = "wicaksono"

	var result = name1 == name2
	fmt.Println(result)
}
