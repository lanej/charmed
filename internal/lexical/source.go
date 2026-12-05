package lexical

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
)

func sourceTokens(tokens []chroma.Token, style *chroma.Style, language string) []chroma.Token {
	if language == "bash" || language == "zsh" {
		return shellTokens(tokens, style, language)
	}

	tokens = punctuationTokens(tokens)
	output := make([]chroma.Token, 0, len(tokens))
	toml := tomlContext{lineStart: true}
	pythonDepth := 0

	for index, original := range tokens {
		token := original
		kind := Kind(original, language)

		if language == "python" && original.Type == chroma.Punctuation {
			switch original.Value {
			case "(", "[", "{":
				pythonDepth++
			case ")", "]", "}":
				pythonDepth = max(0, pythonDepth-1)
			}
		}

		switch language {
		case "toml":
			next := ""
			if tomlName(original) {
				next = neighbor(tokens, index, 1)
			}

			kind = toml.kind(original, next, kind)
		case "yaml":
			kind = yamlKind(original, kind)
		case "python", "typescript":
			kind = codeKind(tokens, index, language, kind, pythonDepth)
		}

		if kind != original.Type && supported(style, kind) {
			token.Type = kind
		}

		switch {
		case language == "yaml" && token.Type == dataReference:
			output = append(output, chroma.Token{Type: chroma.Punctuation, Value: token.Value[:1]}, chroma.Token{Type: dataReference, Value: token.Value[1:]})
		case (language == "toml" || language == "yaml") && (token.Type == chroma.NameProperty || token.Type == chroma.GenericHeading || token.Type == dataKey):
			output = append(output, namedTokens(token)...)
		case supported(style, chroma.LiteralStringEscape):
			output = append(output, Escapes(token, language)...)
		default:
			output = append(output, token)
		}
	}

	return output
}

func punctuationTokens(tokens []chroma.Token) []chroma.Token {
	output := make([]chroma.Token, 0, len(tokens))

	for _, token := range tokens {
		if token.Type == chroma.Punctuation && len(token.Value) > 1 {
			// Markdown coalesces adjacent punctuation; context must not depend on that grouping.
			for _, character := range token.Value {
				output = append(output, chroma.Token{Type: token.Type, Value: string(character)})
			}
		} else {
			output = append(output, token)
		}
	}

	return output
}

func supported(style *chroma.Style, kind chroma.TokenType) bool {
	return style == nil || style.Has(kind)
}

// Look up neighbors only for tokens that use context. Calling this for trivia
// would repeatedly scan the same comment or whitespace run.
func neighbor(tokens []chroma.Token, index, direction int) string {
	for i := index + direction; i >= 0 && i < len(tokens); i += direction {
		if tokens[i].Type.InCategory(chroma.Comment) {
			continue
		}

		if value := strings.TrimSpace(tokens[i].Value); value != "" {
			return value
		}
	}

	return ""
}

func nextOnLine(tokens []chroma.Token, index int) string {
	for _, token := range tokens[index+1:] {
		if strings.ContainsRune(token.Value, '\n') {
			return ""
		}

		if token.Type.InCategory(chroma.Comment) {
			continue
		}

		if value := strings.TrimSpace(token.Value); value != "" {
			return value
		}
	}

	return ""
}

func codeKind(tokens []chroma.Token, index int, language string, kind chroma.TokenType, pythonDepth int) chroma.TokenType {
	token := tokens[index]

	if language == "python" && token.Type == chroma.NameBuiltin && pythonType(token.Value) {
		return chroma.KeywordType
	}

	if language == "typescript" {
		if token.Type == chroma.NameBuiltin && typescriptType(token.Value) {
			return chroma.KeywordType
		}

		if token.Type == chroma.KeywordType {
			// The native annotation rule also captures object literal values.
			if literal := Kind(chroma.Token{Type: chroma.KeywordConstant, Value: token.Value}, language); literal != chroma.KeywordConstant {
				return literal
			}
		}

		if token.Type.InCategory(chroma.Keyword) && (token.Value == "return" || token.Value == "throw") {
			previous, next := neighbor(tokens, index, -1), neighbor(tokens, index, 1)

			switch {
			case previous == "." || previous == "?." || previous == "#" || next == ":" || next == "=" || propertyModifier(tokens, index):
				return chroma.NameProperty
			case next == "<" || next == ";" || next == "}" || nextOnLine(tokens, index) == "" || methodSignature(tokens, index):
				// Generic methods and bare class fields share native keyword tokens.
				return token.Type
			default:
				return Exit
			}
		}
	}

	if token.Type == chroma.Name || token.Type == chroma.NameOther {
		if language == "python" && pythonCall(tokens, index, pythonDepth) || language == "typescript" && neighbor(tokens, index, 1) == "(" {
			return chroma.NameFunction
		}
	}

	return kind
}

func pythonCall(tokens []chroma.Token, index, depth int) bool {
	for _, token := range tokens[index+1:] {
		value := token.Value
		if token.Type.InCategory(chroma.Text) {
			value = strings.ReplaceAll(strings.ReplaceAll(value, "\\\r\n", ""), "\\\n", "")
		}

		if depth == 0 && strings.ContainsRune(value, '\n') {
			return false
		}

		if token.Type.InCategory(chroma.Comment) || strings.TrimSpace(value) == "" {
			continue
		}

		return token.Type == chroma.Punctuation && value == "("
	}

	return false
}

func propertyModifier(tokens []chroma.Token, index int) bool {
	for i := index + 1; i < len(tokens); i++ {
		value := strings.TrimSpace(tokens[i].Value)
		if value == "" || tokens[i].Type.InCategory(chroma.Comment) {
			continue
		}

		switch value {
		case "!:", "?:":
			// Coalesced operators in Markdown represent the same field suffix.
			return true
		case "!", "?":
			return neighbor(tokens, i, 1) == ":"
		default:
			return false
		}
	}

	return false
}

func methodSignature(tokens []chroma.Token, index int) bool {
	if neighbor(tokens, index, 1) != "(" {
		return false
	}

	depth := 0

	for i := index + 1; i < len(tokens); i++ {
		if tokens[i].Type != chroma.Punctuation {
			continue
		}

		switch tokens[i].Value {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				next := neighbor(tokens, i, 1)
				return next == "{" || next == ":"
			}
		}
	}

	return false
}

func pythonType(value string) bool {
	switch value {
	case "bool", "bytearray", "bytes", "complex", "dict", "float", "frozenset", "int", "list", "memoryview", "object", "range", "set", "slice", "str", "tuple", "type":
		return true
	default:
		return false
	}
}

func typescriptType(value string) bool {
	switch value {
	case "Array", "Boolean", "Date", "Error", "Function", "Number", "Object", "RegExp", "String":
		return true
	default:
		return false
	}
}
