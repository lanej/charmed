package lexical

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
)

// Escapes splits native quoted-string tokens without interpreting their values.
// Literal TOML and YAML single-quoted strings retain their raw-string semantics.
func Escapes(token chroma.Token, language string) []chroma.Token {
	eligible := token.Type == chroma.LiteralStringDouble || (language == "typescript" && (token.Type == chroma.LiteralStringSingle || token.Type == chroma.LiteralStringBacktick))
	if !eligible || (language != "json" && language != "toml" && language != "yaml" && language != "typescript") {
		return []chroma.Token{token}
	}

	parts := []chroma.Token{}
	start := 0

	for index := 0; index < len(token.Value); index++ {
		if token.Value[index] != '\\' {
			continue
		}

		length := escapeLength(token.Value[index:], language)
		if length == 0 {
			continue
		}

		if start < index {
			parts = append(parts, chroma.Token{Type: token.Type, Value: token.Value[start:index]})
		}

		parts = append(parts, chroma.Token{Type: chroma.LiteralStringEscape, Value: token.Value[index : index+length]})
		index += length - 1
		start = index + 1
	}

	if start < len(token.Value) {
		parts = append(parts, chroma.Token{Type: token.Type, Value: token.Value[start:]})
	}

	return parts
}

func escapeLength(value, language string) int {
	if len(value) < 2 {
		return 0
	}

	simple := "\"\\bfnrt"
	if language == "json" {
		simple += "/"
	}

	if language == "yaml" || language == "typescript" {
		simple += "0av' /N_LP\n\r"
	}

	if strings.ContainsRune(simple, rune(value[1])) {
		return 2
	}

	digits := 0

	switch value[1] {
	case 'u':
		if language == "typescript" && len(value) > 2 && value[2] == '{' {
			return codePointEscapeLength(value)
		}

		digits = 4
	case 'U':
		if language == "toml" || language == "yaml" {
			digits = 8
		}
	case 'x':
		if language == "yaml" || language == "typescript" {
			digits = 2
		}
	}

	if digits == 0 || len(value) < digits+2 {
		return 0
	}

	for _, char := range value[2 : digits+2] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", char) {
			return 0
		}
	}

	return digits + 2
}

func codePointEscapeLength(value string) int {
	end := 3
	for end < len(value) && strings.ContainsRune("0123456789abcdefABCDEF", rune(value[end])) {
		end++
	}

	if end == 3 || end == len(value) || value[end] != '}' {
		return 0
	}

	point, err := strconv.ParseUint(value[3:end], 16, 32)
	if err != nil || point > utf8.MaxRune {
		return 0
	}

	return end + 1
}
