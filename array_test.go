package gotutorial

import (
	"fmt"
	"testing"
)

func TestArrayDataType(t *testing.T) {

	/*
		Array can't increase, must defined at first,
		[x] is total length of array
	*/
	var names [3]string
	names[0] = "Eko"

	fmt.Println(names)

	// init array in variable
	var full_name = [2]string{
		"Yoga",
		"Wicaksono",
	}
	fmt.Println(full_name)

	// if unknow the length of array
	var completed_name = [...]string{
		"udin",
		"bejo",
		"rudy",
	}
	fmt.Println(completed_name)

}
