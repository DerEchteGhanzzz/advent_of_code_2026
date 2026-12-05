package utils

import (
	"os"
)

func ParseFile(day string, isTest bool) string {
	var fileName = "input.txt"
	if isTest {
		fileName = "test-" + fileName
	}
	bytes, err := os.ReadFile(day + "/" + fileName)
	if err != nil {
		return ""
	}
	return string(bytes)
}
