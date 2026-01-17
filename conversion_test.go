/*
  THIS IS DOCUMENTATION TUTORIAL FOR Conversion and Type Declarations
*/

package gotutorial

import (
	"fmt"
	"testing"
)

func TestConversion(t *testing.T) {

	type NoKTP string

	var name = "yoga wicaksono"
	var e = name[0]
	fmt.Println(e)

	var ktpEko NoKTP = "321717171232"
	fmt.Println(ktpEko)
}
