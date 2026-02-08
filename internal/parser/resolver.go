package parser

import (
	"regexp"
	"strings"
)

// ExtractDottedExpression is a helper function that extracts the full dotted expression at the given line and character position in the content.
// E.g. if the content is "var x = foo.bar.baz;" and the position is on the 'b' in 'baz', it should return "foo.bar.baz".
func ExtractDottedExpression(content string, line int,
	character int) string {
	lines := strings.Split(content, "\n")
	if line < 0 || line >= len(lines) {
		return ""
	}
	text := lines[line]

	re := regexp.MustCompile(`[a-zA-Z_]\w*(?:\.\w+)*`)
	matches := re.FindAllStringIndex(text, -1)
	for _, m := range matches {
		if character >= m[0] && character <= m[1] {
			return text[m[0]:m[1]]
		}
	}
	return ""
}
