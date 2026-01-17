package gotutorial

import (
	"fmt"
	"testing"
)

type Person struct {
	Name string
	Age  int
}

func TestFormatter(t *testing.T) {

	p := Person{
		"Rudy", 25,
	}

	// %v, Default Format (value)
	// %+v Default format with data
	fmt.Printf("%v", p)

}
