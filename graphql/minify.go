package graphql

import (
	"strings"
	"unicode"
)

// MinifyQuery strips comments and redundant whitespace from a GraphQL query
// while preserving string literals and block strings.
func MinifyQuery(query string) string {
	var b strings.Builder
	b.Grow(len(query))

	n := len(query)
	inString := false
	inBlockString := false
	inComment := false
	needSpace := false

	for i := 0; i < n; i++ {
		ch := query[i]

		if inComment {
			if ch == '\n' || ch == '\r' {
				inComment = false
				needSpace = b.Len() > 0
			}
			continue
		}

		if inBlockString {
			b.WriteByte(ch)
			if ch == '"' && i+2 < n && query[i+1] == '"' && query[i+2] == '"' && (i == 0 || query[i-1] != '\\') {
				b.WriteString(`""`)
				i += 2
				inBlockString = false
			}
			continue
		}

		if inString {
			b.WriteByte(ch)
			if ch == '"' && (i == 0 || query[i-1] != '\\') {
				inString = false
			}
			continue
		}

		if ch == '#' {
			inComment = true
			continue
		}

		if ch == '"' {
			if needSpace {
				last := b.String()[b.Len()-1]
				if !isPunctuator(last) {
					b.WriteByte(' ')
				}
				needSpace = false
			}
			if i+2 < n && query[i+1] == '"' && query[i+2] == '"' {
				b.WriteString(`"""`)
				i += 2
				inBlockString = true
			} else {
				b.WriteByte(ch)
				inString = true
			}
			continue
		}

		if unicode.IsSpace(rune(ch)) || ch == ',' {
			if b.Len() > 0 {
				needSpace = true
			}
			continue
		}

		if isPunctuator(ch) {
			needSpace = false
			b.WriteByte(ch)
			continue
		}

		if needSpace {
			last := b.String()[b.Len()-1]
			if !isPunctuator(last) {
				b.WriteByte(' ')
			}
			needSpace = false
		}
		b.WriteByte(ch)
	}

	return b.String()
}

func isPunctuator(ch byte) bool {
	switch ch {
	case '!', '$', '&', '(', ')', '.', ':', '=', '@', '[', ']', '{', '|', '}':
		return true
	default:
		return false
	}
}
