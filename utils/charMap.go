package utils

import (
	"strings"
)

func ToCharMap(input []string) [][]string {
	charMap := make([][]string, len(input))
	for j, line := range input {
		charMap[j] = make([]string, len(line))
		for i, ch := range strings.Split(line, "") {
			charMap[j][i] = ch
		}
	}
	return charMap
}

func CharMapToString(charMap [][]string) string {
	var result strings.Builder
	for _, row := range charMap {
		for _, ch := range row {
			result.WriteString(ch)
		}
		result.WriteString("\n")
	}
	return result.String()
}
