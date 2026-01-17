package gotutorial

import (
	"fmt"
	"testing"
)

func TestLooping(t *testing.T) {
	var count = 10

	laptop := []string{
		"Asus", "Macbook", "Hp", "Advan",
	}

	for i := 0; i < count; i++ {
		fmt.Println(i)
	}

	/*
		For Range can use for Array,Slice,Map
	*/
	for i, v := range laptop {
		fmt.Printf("Index: %v, Value: %v\n", i, v)
	}
}
