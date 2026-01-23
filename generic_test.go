package gotutorial

import (
	"fmt"
	"testing"
)

/*
	In Golang, Generic need Type Constraint
*/

// Generic function that works with any comparable types
func FindIndex[T comparable](slice []T, target T) int {
	for index, value := range slice {
		if value == target {
			return index
		}
	}
	// if not found -1
	return -1
}

// Generic function with multiple type
func Map[T any, U any](slice []T, fn func(T) U) []U {

	result := make([]U, len(slice))
	for index, value := range slice {
		result[index] = fn(value)
	}
	return result
}

// Generic Stack
type Stack[T any] struct {
	Items []T
}

// Push Stack
func (s *Stack[T]) Push(item T) {
	s.Items = append(s.Items, item)
}

// Pop
func (s *Stack[T]) Pop(item T) {

}

// Type Set
type Number interface {
	int | int8 | int16 | int32 | int64
}

func Min[T Number](first, second T) T {
	if first < second {
		return first
	} else {
		return second
	}
}

// Type Aproximation (~)
type Ordered interface {
	~int | ~int64
}

// Age can match with Ordered
type Age int

func TestGeneric(t *testing.T) {

	findInx := FindIndex([]string{"udin", "rudy", "setiawan"}, "sanur")

	fmt.Println(findInx)

	words := []string{"apple", "banana", "cake"}
	doubled := Map(words, func(s string) int { return len(s) })

	fmt.Println(doubled)

	fmt.Println(Min(10, 22))

}
