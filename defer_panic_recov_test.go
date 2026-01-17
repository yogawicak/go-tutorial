package gotutorial

import (
	"fmt"
	"testing"
)

func logging() {
	fmt.Println("ini logg")
}

func runDatabase(error bool) {
	fmt.Println("Run Database")
	defer logging()
	defer catchError()
	if error {
		panic("ADA ERROR")
	}
}

func catchError() {
	// if str, ok := i.(string); ok {
	// 	fmt.Printf("Error String: %v", str)
	// } else {
	// 	fmt.Printf("Error Random: %v", i)
	// }

	message := recover()
	fmt.Println("Awas ada error", message)
}

func TestDeferPanicRecov(t *testing.T) {
	runDatabase(true)

}
