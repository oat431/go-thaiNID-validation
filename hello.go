package main

import "fmt"

func main() {
	validID := "3490623341850"
	resultValid := IsValidNationalID(validID)
	fmt.Printf("ID %s is: %s\n", validID, resultValid)

	invalidID := "3490623341851"
	resultInvalid := IsValidNationalID(invalidID)
	fmt.Printf("ID %s is: %s\n", invalidID, resultInvalid)
}
