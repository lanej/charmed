package lexical

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
)

type tomlContext struct {
	lineStart bool
	section   bool
	value     bool
	depth     int
}

func (context *tomlContext) kind(token chroma.Token, next string, fallback chroma.TokenType) chroma.TokenType {
	if strings.TrimSpace(token.Value) == "" {
		if strings.ContainsRune(token.Value, '\n') {
			context.lineStart, context.section = true, false
			if context.depth == 0 {
				context.value = false
			}
		}

		return fallback
	}

	if context.lineStart && !context.value && (token.Value == "[" || token.Value == "[[") {
		context.section = true
	}

	context.lineStart = false
	if token.Type == chroma.Punctuation && !context.section {
		for _, character := range token.Value {
			switch character {
			case '=':
				context.value = true
			case '[', '{':
				context.depth++
			case ']', '}':
				context.depth = max(0, context.depth-1)
			}
		}
	}

	name := tomlName(token)
	if name && context.section {
		return chroma.GenericHeading
	}

	if name && (!context.value || next == "=" || next == "." || token.Type == chroma.NameOther) {
		return chroma.NameProperty
	}

	return fallback
}

func tomlName(token chroma.Token) bool {
	return token.Type == chroma.NameOther || token.Type == chroma.LiteralStringDouble || token.Type == chroma.LiteralStringSingle || token.Type == chroma.KeywordConstant || token.Type.InSubCategory(chroma.LiteralNumber)
}

func yamlKind(token chroma.Token, fallback chroma.TokenType) chroma.TokenType {
	switch token.Type { //nolint:exhaustive // Refine only native YAML scalar and reference categories.
	case chroma.NameTag:
		return dataKey
	case chroma.Literal:
		if token.Value == "~" || token.Value == "null" || token.Value == "Null" || token.Value == "NULL" {
			return Null
		}

		return chroma.LiteralString
	case chroma.CommentPreproc:
		switch {
		case strings.HasPrefix(token.Value, "!!"):
			return chroma.KeywordType
		case strings.HasPrefix(token.Value, "&") || strings.HasPrefix(token.Value, "*"):
			return dataReference
		}
	}

	return fallback
}

func namedTokens(token chroma.Token) []chroma.Token {
	value := token.Value
	if len(value) > 1 && (value[0] == '"' || value[0] == '\'') {
		for index := 1; index < len(value); index++ {
			if value[index] == '\'' && value[0] == '\'' && index+1 < len(value) && value[index+1] == '\'' {
				index++
				continue
			}

			if value[index] == '\\' && value[0] == '"' {
				index++
				continue
			}

			if value[index] == value[0] {
				return []chroma.Token{
					{Type: chroma.Punctuation, Value: value[:1]},
					{Type: token.Type, Value: value[1:index]},
					{Type: chroma.Punctuation, Value: value[index:]},
				}
			}
		}
	}

	return []chroma.Token{token}
}
