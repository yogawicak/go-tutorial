/*
THIS IS DOCUMENTATION TUTORIAL FOR Variable
*/
package gotutorial

import (
	"fmt"
	"testing"
)

func TestVariable(t *testing.T) {
	const URL = "https://google.com"

	// multiple create variable
	const (
		first_name = "Yoga"
		last_name  = "Wicaksono"
	)

	fmt.Println(first_name)
}
