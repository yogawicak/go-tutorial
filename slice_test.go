package gotutorial

import (
	"fmt"
	"testing"
)

/*
slice is used more often than array, use array when need a fixed size
*/
func TestSlice(t *testing.T) {

	/*
		Function in slice
		len(slice)
		cap(slice)
		append(slice, data)
		make([]TypeData, length, capacity)
		copy(destination, source)
	*/

	var fruits = [6]string{
		"Apple", "Banana", "Honeydew", "Cherry", "Fig", "Grape",
	}

	fmt.Println(fruits[0:5])

	var fruits_length = len(fruits[1:4])
	fmt.Println(fruits_length)

	response := make([]string, 4)
	// alternative, can using copy
	// for i, f := range fruits {
	// 	response[i] = f
	// }
	copy(response, fruits[:])

	fmt.Println(response)

	/*
		Be careful when create array & slice
	*/
	thisArray := [...]float64{-1, -2, -3, -4}
	thisSlice := []uint8{1, 2, 4, 10}
	fmt.Println(thisArray, thisSlice)

}
