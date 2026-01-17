package gotutorial

import (
	"errors"
	"fmt"
	"testing"
)

type Computer interface {
	UpgradeCore(addCores int) error
	UpgradeMem(addMem int)
}

type Desktop struct {
	Brand    string
	MemValue int
	CpuCore  int
	CpuBrand string
}

func (d *Desktop) UpgradeCore(core int) {
	d.CpuCore += core
}

func (d *Desktop) UpgradeMem(mem int) {
	d.MemValue += mem
}

type Laptop struct {
	Brand    string
	MemValue int
	CpuCore  int
	CpuBrand string
}

func (l *Laptop) UpgradeCore(core int) error {
	if l.CpuCore+core > 64 {
		return errors.New("core count cannot exceeded 64")
	} else {
		l.CpuCore += core
	}
	return nil

}

func (l *Laptop) UpgradeMem(mem int) {
	l.MemValue += mem
}

// implement interface as function parameters
func AddCoreandMem(c Computer) {

}

// interface as return types
// func CreateComputer(computerType string, computerBrand string, computerMem int, computerCore int) Computer {
// 	if computerType == "laptop" {
// 		return &Laptop{
// 			Brand:    computerBrand,
// 			MemValue: computerMem,
// 			CpuCore:  computerCore,
// 		}
// 	}

// 	return &Desktop{
// 		Brand:    computerBrand,
// 		MemValue: computerMem,
// 		CpuCore:  computerCore,
// 	}
// }

// interface as struct fields
type Office struct {
	computers []Computer
	mainPC    Computer
}

func TestStruct(t *testing.T) {
	var macbook Laptop
	macbook.Brand = "MACBOOK"
	macbook.MemValue = 16

	fmt.Printf("%v", macbook)

	// structs literal (common used)
	asus := Laptop{
		Brand:    "ASUS",
		CpuBrand: "INTEL",
		CpuCore:  4,
	}
	fmt.Printf("%v", asus)

	// upgrade core
	// ✅ BEST - idiomatic Go (what you should use)
	if err := asus.UpgradeCore(9); err != nil {
		fmt.Println("Upgrade failed", err)
	} else {
		fmt.Printf("UPGRADE to %v", asus.CpuCore)
	}

	// interface as variables
	// var device Computer

}
