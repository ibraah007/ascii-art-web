package banner

import (
	"os"
	"strings"
)

// LoadBanner reads a banner file and returns
// a map where each rune (character) maps to its ASCII art
func LoadBanner(path string) (map[rune][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	asciiMap := make(map[rune][]string)

	char := rune(32) // ASCII starts at space
	for i := 0; i+7 < len(lines); i += 9 {
		asciiMap[char] = lines[i : i+8]
		char++
	}

	return asciiMap, nil
}

