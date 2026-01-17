package gotutorial

import (
	"fmt"
	"testing"
)

func TestMap(t *testing.T) {

	/*
		Function in map:
		len(map)
		map(key)
		map(key) = value
		make(map[TypeKey]TypeValue)
		delete(map,key)
	*/

	var person = map[string]string{
		"name":    "yoga",
		"address": "jakarta",
	}

	// delete key name
	delete(person, "name")

	fmt.Println(person)
}
