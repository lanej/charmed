// Package lexical maps Chroma's lexical classifications to Charmed's theme.
package lexical

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/lanej/charmed/theme"
)

// These private refinements remain in Chroma's keyword category so ordinary
// keyword styling still inherits when a theme does not configure the finer role.
const (
	True chroma.TokenType = 1090 + iota
	False
	Null
	Exit
)

// These refinements stay in their original Chroma categories for profiles that
// use the broader name and punctuation roles.
const (
	goBuiltinType chroma.TokenType = 2090 + iota
	goBuiltinFunction
	shellVariableReference
	rustLifetime
	rustLifetimeOrLabel
	shellInterpolation  chroma.TokenType = 3190
	coarseInterpolation chroma.TokenType = 3191
	goOperator          chroma.TokenType = 5090
	rustAttribute       chroma.TokenType = 6190
)

// Kind refines native tokens where their meaning depends on the source language.
func Kind(token chroma.Token, language string) chroma.TokenType {
	// Shell lexers also mark unquoted arguments such as `echo return` as keywords.
	if token.Type.InCategory(chroma.Keyword) && !shell(language) {
		switch strings.ToLower(token.Value) {
		case "return", "throw", "raise":
			return Exit
		}
	}

	if token.Type == chroma.KeywordConstant {
		switch token.Value {
		case "true", "True":
			return True
		case "false", "False":
			return False
		case "null", "nil", "None":
			return Null
		}
	}

	if strings.EqualFold(language, "go") || strings.EqualFold(language, "golang") {
		switch {
		case token.Type == chroma.NameBuiltin && GoType(token.Value):
			return goBuiltinType
		case token.Type == chroma.NameBuiltin:
			return goBuiltinFunction
		case token.Type == chroma.Punctuation && len(token.Value) == 1 && strings.Contains("|^<>=!~", token.Value):
			return goOperator
		}
	}

	if shell(language) {
		switch token.Type { //nolint:exhaustive // Only shell expansion tokens need language-specific meaning.
		case chroma.NameVariable:
			return shellVariableReference
		case chroma.LiteralStringInterpol:
			return shellInterpolation
		}
	}

	if strings.EqualFold(language, "rust") || strings.EqualFold(language, "rs") {
		switch {
		case token.Type == chroma.NameBuiltin && (token.Value == "'static" || token.Value == "'_"):
			return rustLifetime
		case token.Type == chroma.CommentPreproc:
			// The native token includes the attribute's punctuation and arguments.
			return rustAttribute
		case token.Type == chroma.LiteralStringInterpol:
			// Chroma supplies a whole format field, including its name and options.
			return coarseInterpolation
		case token.Type == chroma.NameAttribute:
			// Chroma shares this category between lifetime names and loop labels.
			return rustLifetimeOrLabel
		}
	}

	if token.Type == chroma.LiteralStringInterpol {
		switch token.Value {
		case "{", "}", "${", "#{":
			return token.Type
		default:
			// Native format-like literals and shorthand references include content
			// beyond a delimiter; retain the string without inferring expression scope.
			return coarseInterpolation
		}
	}

	return token.Type
}

// GoType recognizes the predeclared types in source snippets and conversions.
func GoType(name string) bool {
	switch name {
	case "any", "comparable", "bool", "byte", "rune", "string", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "complex64", "complex128", "error":
		return true
	default:
		return false
	}
}

// Iterator preserves original types for a caller-supplied Chroma style that
// omits finer roles. A nil style refines every supported token category.
func Iterator(tokens chroma.Iterator, style *chroma.Style, language string) chroma.Iterator {
	var (
		previous chroma.Token
		pending  []chroma.Token
	)

	next := func() chroma.Token {
		if len(pending) == 0 {
			return tokens()
		}

		token := pending[0]
		pending = pending[1:]

		return token
	}
	peek := func(index int) chroma.Token {
		for len(pending) <= index {
			token := tokens()
			pending = append(pending, token)
		}

		return pending[index]
	}

	return func() chroma.Token {
		token := next()
		kind := Kind(token, language)

		if kind == Exit && javascript(language) && javascriptProperty(previous, peek) {
			// Chroma also labels reserved property names as keywords.
			kind = token.Type
		}

		if !trivia(token) {
			previous = token
		}

		if kind != token.Type && (style == nil || style.Has(kind)) {
			token.Type = kind
		}

		return token
	}
}

func trivia(token chroma.Token) bool {
	return token.Type.InCategory(chroma.Comment) || strings.TrimSpace(token.Value) == ""
}

func javascript(language string) bool {
	switch strings.ToLower(language) {
	case "javascript", "js", "javascriptreact", "jsx", "typescript", "ts", "typescriptreact", "tsx":
		return true
	default:
		return false
	}
}

func shell(language string) bool {
	switch strings.ToLower(language) {
	case "shell", "sh", "bash", "zsh", "ksh", "fish", "bash-session", "shellsession", "console":
		return true
	default:
		return false
	}
}

func javascriptProperty(previous chroma.Token, peek func(int) chroma.Token) bool {
	if previous.Type.InCategory(chroma.Punctuation) && strings.HasSuffix(previous.Value, ".") {
		return true
	}

	token, index := significant(peek, 0)
	if token.Value == ":" {
		return true
	}

	if !token.Type.InCategory(chroma.Punctuation) || !strings.HasPrefix(token.Value, "(") {
		return false
	}

	// Reserved method names share the keyword token. Match only their parameter
	// parentheses; strings and comments cannot supply structural punctuation.
	depth := 0

	for token != chroma.EOF {
		if token.Type.InCategory(chroma.Punctuation) {
			for offset, char := range token.Value {
				switch char {
				case '(':
					depth++
				case ')':
					depth--
					if depth == 0 {
						if rest := token.Value[offset+1:]; rest != "" {
							return strings.HasPrefix(rest, "{")
						}

						next, _ := significant(peek, index)

						return strings.HasPrefix(next.Value, "{") || next.Value == ":"
					}
				}
			}
		}

		token, index = significant(peek, index)
	}

	return false
}

func significant(peek func(int) chroma.Token, index int) (chroma.Token, int) {
	for {
		token := peek(index)
		index++

		if token == chroma.EOF || !trivia(token) {
			return token, index
		}
	}
}

// Color returns a specific lexical role when one is configured. Otherwise
// callers retain their existing category defaults or Chroma inheritance.
func Color(kind chroma.TokenType, t theme.Theme) color.Color {
	switch kind { //nolint:exhaustive // Unlisted Chroma kinds inherit the existing lexical category.
	case chroma.NameFunction, chroma.NameFunctionMagic, goBuiltinFunction:
		return t.Lexical.Function
	case chroma.KeywordType, chroma.NameClass, goBuiltinType:
		return t.Lexical.Type
	case chroma.Operator, chroma.OperatorWord, chroma.NameOperator, goOperator:
		return t.Lexical.Operator
	case True:
		return t.Lexical.BooleanTrue
	case False:
		return t.Lexical.BooleanFalse
	case Null:
		return t.Lexical.Null
	case Exit:
		return t.Lexical.Exit
	case chroma.NameConstant, chroma.KeywordConstant:
		return t.Lexical.Constant
	case chroma.Name, chroma.NameOther, chroma.NameVariable, rustLifetimeOrLabel:
		return t.Lexical.Variable
	case shellVariableReference:
		return inheritedColor(t.Lexical.VariableReference, t.Lexical.Variable)
	case shellInterpolation:
		return inheritedColor(t.Lexical.VariableReference, inheritedColor(t.Lexical.Interpolation, t.Lexical.Special))
	case chroma.NameBuiltinPseudo, chroma.NameVariableMagic:
		return t.Lexical.Receiver
	case chroma.LiteralStringEscape:
		return inheritedColor(t.Lexical.Escape, t.Lexical.Special)
	case chroma.LiteralStringInterpol:
		return inheritedColor(t.Lexical.Interpolation, t.Lexical.Special)
	case chroma.NameDecorator:
		return inheritedColor(t.Lexical.Annotation, t.Lexical.Special)
	case rustAttribute:
		return t.Lexical.Special
	case rustLifetime:
		return t.Lexical.Lifetime
	case chroma.LiteralStringSymbol:
		return t.Lexical.Symbol
	case chroma.GenericHeading, chroma.GenericSubheading:
		return t.Lexical.Section
	default:
		return nil
	}
}

// Entries adds only configured roles, preserving a partial theme's inherited styles.
func Entries(entries chroma.StyleEntries, t theme.Theme) {
	for _, kinds := range [][]chroma.TokenType{chroma.TokenTypeValues(), {True, False, Null, goBuiltinType, goBuiltinFunction, goOperator, shellVariableReference, shellInterpolation, rustLifetime, rustLifetimeOrLabel, rustAttribute}} {
		for _, kind := range kinds {
			if c := Color(kind, t); c != nil {
				entries[kind] = hex(c)
			}
		}
	}

	// Preserve ordinary string inheritance for unsplit interpolation spans.
	// A concrete entry lets Iterator distinguish our style from caller styles.
	entries[coarseInterpolation] = "nobold noitalic " + entries[chroma.LiteralString]

	if t.Lexical.Exit != nil {
		entries[Exit] = "nobold noitalic " + hex(t.Lexical.Exit)
	}

	// Name is also Chroma's generic category. Restore the more specific key
	// and member roles after assigning ordinary variables their own color.
	if t.Lexical.Variable != nil && t.Syntax.Name != nil {
		for _, kind := range []chroma.TokenType{chroma.NameTag, chroma.NameAttribute, chroma.NameProperty, chroma.NameVariableClass, chroma.NameVariableInstance} {
			entries[kind] = hex(t.Syntax.Name)
		}
	}
}

func inheritedColor(role, fallback color.Color) color.Color {
	if role != nil {
		return role
	}

	return fallback
}

func hex(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}
