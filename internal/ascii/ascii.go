package ascii

import (
	"strings"
)

// checks if an input string is strictly composed of newline sequences
func IsOnlyNewLines(s string) bool {
	replaced := strings.ReplaceAll(s, "\\n", "")
	return len(replaced) == 0
}

// construction of the visual representation pattern blocks
func Render(input string, bannerLines []string) string {
	if input == "" {
		return ""
	}
	if IsOnlyNewLines(input) {
		newLinesCount := strings.Count(input, "\\n")
		return strings.Repeat("\n", newLinesCount)
	}
	var sb strings.Builder
	words := strings.Split(input, "\\n")

	// find out if we have trailing empty splits to structure formatting properly
	for i, word := range words {
		if word == "" {
			// if its a structural split between valid text sections, add an empty line block
			if i < len(words)-1 {
				sb.WriteString("\n")
			}
			continue
		}
		// grid generation loop for each line level of an 8 character template height
		for line := 0; line < 8; line++ {
			lineOutput := ""
			for _, r := range word {
				if r >= 32 && r <= 126 {
					lineIndex := int(r-32)*9 + 1 + line
					if lineIndex < len(bannerLines) {
						lineOutput += bannerLines[lineIndex]
					}
				}
			}
			sb.WriteString(lineOutput + "\n")
		}
	}
	return sb.String()
}

// ADD THIS HELPER: Translates raw HTML text form linebreaks into your custom "\n" protocol
func ConvertWebNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\\n")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}