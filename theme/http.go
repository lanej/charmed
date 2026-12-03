package theme

import "image/color"

// HTTPColors are categorical method roles, independent of response severity.
type HTTPColors struct{ Read, Create, Change, Delete, Meta, Other color.Color }

// SyntaxColors describe lexical meaning independently of interaction and status.
type SyntaxColors struct{ Keyword, String, Number, Name, Comment color.Color }

// LexicalColors extends the basic syntax palette for lexers that distinguish finer roles.
// A nil role lets consumers retain their existing keyword, name or base-text style.
type LexicalColors struct {
	Function, Type, Operator, BooleanTrue, BooleanFalse, Null, Special color.Color
	Variable, Receiver, Constant, VariableReference, Section           color.Color
	// Escape and Interpolation identify native literal boundaries; Annotation
	// identifies native decorator names. Existing special styling remains
	// the fallback for native escape, interpolation and decorator tokens.
	Escape, Interpolation, Annotation color.Color
	// Lifetime and Symbol distinguish known Rust builtin lifetimes and symbol literals.
	// Nil retains the lexer's broader name or string role.
	Lifetime, Symbol color.Color
	// Exit marks native return, throw and raise keywords in Go, Lua, Python,
	// Ruby and Rust. Nil or other lexers preserve ordinary keyword styling.
	Exit color.Color
}

func httpColors(mode Mode) (HTTPColors, SyntaxColors) {
	var values []color.Color

	switch mode {
	case Light:
		values = colors("#365e70", "#725a20", "#65517f", "#7b4252", "#526176", "#365b78")
	case Dark:
		return HTTPColors{hex(swatchCyan), hex(swatchAmber), hex(swatchLavender), hex(swatchDustyRose), hex(swatchMuted), hex(swatchBlue)},
			SyntaxColors{Keyword: hex(roleSyntaxKeyword), String: hex(roleSyntaxString), Number: hex(roleSyntaxNumber), Name: hex(roleSyntaxMember), Comment: hex(roleSyntaxComment)}
	case Contrast:
		values = colors("#b7dfea", "#f4dfa6", "#d9c8f0", "#f3c6d0", "#b0bdcf", "#c1d9f5")
	case Mono:
		return HTTPColors{}, SyntaxColors{}
	default:
		return HTTPColors{}, SyntaxColors{}
	}

	return HTTPColors{values[0], values[1], values[2], values[3], values[4], values[5]}, SyntaxColors{values[2], values[0], values[1], values[5], values[4]}
}
