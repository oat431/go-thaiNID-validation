package main

import (
	"strconv"
)

const (
	IDLengthWithoutChecksum = 12
	ChecksumBaseMultiplier  = 13
	ChecksumModulus         = 11
)

func lastDigit(generated string) int {
	sum := 0
	for i := 0; i < IDLengthWithoutChecksum; i++ {
		digit, err := strconv.Atoi(string(generated[i]))
		if err != nil {
			return -1
		}

		sum += digit * (ChecksumBaseMultiplier - i)
	}

	return (ChecksumModulus - (sum % ChecksumModulus)) % 10
}

func IsValidNationalID(nationalID string) string {
	if len(nationalID) != IDLengthWithoutChecksum+1 {
		return "invalid"
	}

	lastChar := string(nationalID[len(nationalID)-1])
	lastDigitInt, err := strconv.Atoi(lastChar)

	if err != nil {
		return "invalid"
	}

	calculatedChecksum := lastDigit(nationalID[:IDLengthWithoutChecksum])

	if calculatedChecksum == lastDigitInt {
		return "valid"
	}
	return "invalid"
}
