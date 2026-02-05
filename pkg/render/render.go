package render

import "strings"

// CaptureRenderText returns ASCII art as a string
func CaptureRenderText(text string, banner map[rune][]string) string {
	var sb strings.Builder

	// Split text by newlines to handle multiple lines
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		// Each line has 8 rows in the banner
		for row := 0; row < 8; row++ {
			for _, char := range line {
				if art, ok := banner[char]; ok {
					sb.WriteString(art[row])
				} else {
					// If character not found in banner, add spaces
					sb.WriteString(" ")
				}
			}
			sb.WriteString("\n")
		}
		// Add an empty line between text lines
		sb.WriteString("\n")
	}

	return sb.String()
}
