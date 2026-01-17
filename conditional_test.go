package gotutorial

import (
	"fmt"
	"testing"
)

func TestConditional(t *testing.T) {
	var phone = map[string]string{
		"brand": "OPPO",
		"ram":   "16",
	}
	name := "BUDI"

	if name == "BUDI" {
		fmt.Println("Salah budi")
	} else {
		fmt.Println("Budi benar")
	}

	// if short statement
	if value, ok := phone["cpu"]; ok {
		fmt.Println("Found", value)
	} else {
		fmt.Println("Not found")
	}

	/*
		Switch case
	*/
	switch val, _ := phone["brand"]; val {
	case "OPPO":
		fmt.Println("mantap")
	case "XIAOMI":
		fmt.Println("lumayan lah")
	case "SAMSUNG":
		fmt.Println("debes")
	default:
		fmt.Println("selain itu jelek")
	}

}
