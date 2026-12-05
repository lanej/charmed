package lexical

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"mvdan.cc/sh/v3/syntax"
)

// SourceLanguage preserves shell dialect information that is lost when Chroma
// resolves both Bash and Zsh to the same lexer. Other lexers keep their canonical name.
func SourceLanguage(hint, canonical string) string {
	if canonical != "Bash" {
		return canonical
	}

	base := strings.ToLower(filepath.Base(hint))
	switch base {
	case "zsh", ".zshrc", ".zshenv", ".zlogin", ".zlogout", ".zprofile", "zshrc", "zshenv", "zlogin", "zlogout", "zprofile":
		return "zsh"
	case "ksh":
		return "ksh"
	}

	switch filepath.Ext(base) {
	case ".zsh":
		return "zsh"
	case ".ksh":
		return "ksh"
	default:
		return canonical
	}
}

type shellSpan struct {
	start, end int
	kind       chroma.TokenType
}

// Shell syntax supplies exact byte ranges. Keep Chroma's spelling, whitespace,
// and remaining classes, including on incomplete or unsupported shell fragments.
func shellTokens(tokens []chroma.Token, style *chroma.Style, language string) []chroma.Token {
	source := chroma.Stringify(tokens...)

	variant := syntax.LangBash
	if language == "zsh" {
		variant = syntax.LangZsh
	}

	file, err := syntax.NewParser(syntax.Variant(variant)).Parse(strings.NewReader(source), "")

	var spans []shellSpan

	if err == nil {
		spans = shellSpans(file, len(source))
	}

	out := make([]chroma.Token, 0, len(tokens))
	offset := 0

	for _, token := range tokens {
		kind := Kind(token, language)
		if !supported(style, kind) {
			kind = token.Type
		}

		for len(token.Value) != 0 {
			end := offset + len(token.Value)
			next := end
			partKind := kind

			if len(spans) > 0 {
				span := spans[0]
				if span.start > offset {
					next = min(end, span.start)
				} else {
					next = min(end, span.end)
					// Preserve native builtins in command position. A Chroma
					// text token may include adjacent words on Markdown's coalesced path.
					if (span.kind != chroma.NameFunction || token.Type == chroma.Text) && supported(style, span.kind) {
						partKind = span.kind
					}

					if next == span.end {
						spans = spans[1:]
					}
				}
			}

			out = append(out, chroma.Token{Type: partKind, Value: token.Value[:next-offset]})
			token.Value = token.Value[next-offset:]
			offset = next
		}
	}

	return out
}

func shellSpans(file *syntax.File, size int) []shellSpan {
	var spans []shellSpan

	addName := func(name *syntax.Lit, kind chroma.TokenType) {
		if name != nil && syntax.ValidName(strings.ReplaceAll(name.Value, "-", "_")) {
			spans = append(spans, shellSpan{int(name.Pos().Offset()), int(name.End().Offset()), kind})
		}
	}

	syntax.Walk(file, func(n syntax.Node) bool {
		switch node := n.(type) {
		case *syntax.FuncDecl:
			addName(node.Name, chroma.NameFunction)

			for _, name := range node.Names {
				addName(name, chroma.NameFunction)
			}
		case *syntax.CallExpr:
			if len(node.Args) > 0 && len(node.Args[0].Parts) == 1 {
				if word, ok := node.Args[0].Parts[0].(*syntax.Lit); ok {
					kind := chroma.NameFunction
					if word.Value == "return" {
						kind = Exit
					}

					addName(word, kind)
				}
			}
		case *syntax.CmdSubst:
			if !node.Backquotes && !node.TempFile && !node.ReplyVar {
				left, right := int(node.Left.Offset()), int(node.Right.Offset())
				spans = append(spans, shellSpan{left, left + 2, shellCommandBoundary}, shellSpan{right, right + 1, shellCommandBoundary})
			}
		case *syntax.Redirect:
			if node.Hdoc != nil {
				spans = appendHeredocReferences(spans, node.Hdoc)
			}
		case *syntax.ParamExp:
			if node.Flags != nil {
				addName(node.Param, shellVariableReference)
			}
		}

		return true
	})

	return orderedShellSpans(spans, size)
}

// Quoted delimiters and escaped dollars produce literal parts. Refine only
// direct parameter names; the existing shell walk owns nested commands and Zsh flags.
func appendHeredocReferences(spans []shellSpan, body *syntax.Word) []shellSpan {
	for _, part := range body.Parts {
		param, ok := part.(*syntax.ParamExp)
		if !ok || param.Flags != nil || param.Param == nil || !syntax.ValidName(param.Param.Value) {
			continue
		}

		start := int(param.Param.Pos().Offset())
		if param.Short && int(param.Dollar.Offset())+1 == start {
			start-- // Include the dollar only for a contiguous $name.
		}

		spans = append(spans, shellSpan{start, int(param.Param.End().Offset()), shellVariableReference})
	}

	return spans
}

// A command substitution's closing delimiter follows its nested commands. An
// ambiguous or invalid range invalidates the overlay, preserving the lexer.
func orderedShellSpans(spans []shellSpan, size int) []shellSpan {
	slices.SortFunc(spans, func(a, b shellSpan) int { return cmp.Compare(a.start, b.start) })

	end := 0
	for _, span := range spans {
		if span.start < end || span.start >= span.end || span.end > size {
			return nil
		}

		end = span.end
	}

	return spans
}
