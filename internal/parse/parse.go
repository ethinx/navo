package parse

import "strings"

// StripComments removes line and block comments, keeping newlines to preserve line structure.
func StripComments(content string) string {
	var b strings.Builder
	b.Grow(len(content))

	inBlock := false
	for i := 0; i < len(content); {
		if inBlock {
			if i+1 < len(content) && content[i] == '*' && content[i+1] == '/' {
				inBlock = false
				i += 2
				continue
			}
			if content[i] == '\n' {
				b.WriteByte('\n')
			}
			i++
			continue
		}

		if i+1 < len(content) && content[i] == '/' && content[i+1] == '*' {
			inBlock = true
			i += 2
			continue
		}
		if content[i] == '#' {
			for i < len(content) && content[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < len(content) && content[i] == '/' && content[i+1] == '/' {
			for i < len(content) && content[i] != '\n' {
				i++
			}
			continue
		}

		b.WriteByte(content[i])
		i++
	}

	return b.String()
}

// LinesNoComments returns trimmed, non-empty lines after stripping comments.
func LinesNoComments(content string) []string {
	cleaned := StripComments(content)
	lines := strings.Split(cleaned, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

// StripInlineComments removes inline comments from a single line, respecting block comments.
func StripInlineComments(line string, inBlock *bool) string {
	var b strings.Builder
	b.Grow(len(line))

	for i := 0; i < len(line); {
		if *inBlock {
			if i+1 < len(line) && line[i] == '*' && line[i+1] == '/' {
				*inBlock = false
				i += 2
				continue
			}
			i++
			continue
		}

		if i+1 < len(line) && line[i] == '/' && line[i+1] == '*' {
			*inBlock = true
			i += 2
			continue
		}
		if line[i] == '#' {
			break
		}
		if i+1 < len(line) && line[i] == '/' && line[i+1] == '/' {
			break
		}

		b.WriteByte(line[i])
		i++
	}

	return strings.TrimSpace(b.String())
}
