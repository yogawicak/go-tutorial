/*
  THIS IS DOCUMENTATION TUTORIAL FOR Data type
*/

package gotutorial

import (
	"fmt"
	"strings"
	"testing"
)

func TestDataType(t *testing.T) {

	/*
		Data Type Integer
		int8 -> minimum value: -128, max value: 127
		int16 -> minimum value: -32768, max value: 32767
		int32 -> minimum value: -2147483647, max value: 2147483647
		int64 -> minimum value: -922xxxx, max value: 922xxxxx (banyak)

		Data type Unsigned Integer
		uint8 -> minimum value: 0, max value: 255
		uint16 -> minimum value: 0, max value: 65535
		uint32 -> minimum value: 0, max value: 429xxx
		uint64 -> minimum value: 0, max value: 184xxxx

		Data type Float
		float32 -> 32 bits (7 decimal digits)
		float64 -> 64 bits (15 decimal digits)
		complex64
		complex128

		Data type Alias
		byte = uint8
		rune = int32
		int = minimal int32
		uint = minimal uint32

		Data type Boolean
		true & false

		Data type String
		with ""
	*/

	a := 123
	println(a)

	name := "yoga wicaksono"
	first_name := strings.Split(name, " ")[0] //return array of string
	last_name := strings.Split(name, " ")[1]
	fmt.Printf("First name: %v , Last name: %v", first_name, last_name)
}
