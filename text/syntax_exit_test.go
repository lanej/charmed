package text_test

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/text"
	"github.com/lanej/charmed/theme"
)

func TestSageSyntaxExitsPreserveOtherLexicalRoles(t *testing.T) {
	for _, example := range []struct {
		language, source string
		checks           []struct{ anchor, token, foreground string }
	}{
		{
			"python",
			"def check(value):\n    try:\n        if value:\n            return value\n        raise ValueError(\"return throw raise\")\n    except ValueError:\n        for item in value:\n            if item:\n                break\n            continue\n    finally:\n        pass\n# return throw raise\nreturn_value = 1\n",
			[]struct{ anchor, token, foreground string }{
				{"return value", "return", "dda783"},
				{"raise ValueError", "raise", "dda783"},
				{"return value", "value", "d7dfd9"},
				{"raise ValueError", "ValueError", "d7dfd9"},
				{"if value:", "if", "acc8b7"},
				{"try:", "try", "acc8b7"},
				{"except ValueError:", "except", "acc8b7"},
				{"finally:", "finally", "acc8b7"},
				{"break", "break", "acc8b7"},
				{"continue", "continue", "acc8b7"},
				{"\"return throw raise\"", "return", "b7cb91"},
				{"# return throw raise", "throw", "9cab9f"},
				{"return_value = 1", "return_value", "d7dfd9"},
				{"return_value = 1", "=", "d7dfd9"},
			},
		},
		{
			"javascript",
			"function check(value) {\n  try { return (value); }\n  catch (error) { throw error; }\n  finally { value = 1; }\n}\nconst returnValue = \"return throw raise\";\n// return throw raise\nobject.return();\ngetObject().return();\nconst payload = {throw: 1};\nconst methods = { return() {}, throw(error) {} };\n",
			[]struct{ anchor, token, foreground string }{
				{"return (value)", "return", "dda783"},
				{"throw error", "throw", "dda783"},
				{"throw error", "error", "d7dfd9"},
				{"try {", "try", "acc8b7"},
				{"catch (error)", "catch", "acc8b7"},
				{"finally {", "finally", "acc8b7"},
				{"const returnValue", "returnValue", "d7dfd9"},
				{"\"return throw raise\"", "throw", "b7cb91"},
				{"// return throw raise", "return", "9cab9f"},
				{"object.return()", "return", "acc8b7"},
				{"{throw: 1}", "throw", "acc8b7"},
				{"getObject().return()", "return", "acc8b7"},
				{"return() {}", "return", "acc8b7"},
				{"throw(error) {}", "throw", "acc8b7"},
			},
		},
		{
			"ruby",
			"def check(value)\n  raise Error if value\n  return value\nend\nobject.raise\n:raise\n",
			[]struct{ anchor, token, foreground string }{
				{"raise Error", "raise", "dda783"},
				{"return value", "return", "dda783"},
				{"raise Error if value", "if", "acc8b7"},
				{"object.raise", "raise", "d7dfd9"},
				{":raise", "raise", "b7cb91"},
			},
		},
		{
			"lua",
			"local function check(value)\n  if value then\n    return value\n  end\nend\n",
			[]struct{ anchor, token, foreground string }{
				{"local function", "local", "acc8b7"},
				{"if value then", "if", "acc8b7"},
				{"if value then", "then", "acc8b7"},
				{"return value", "return", "dda783"},
			},
		},
		{
			"bash",
			"check() {\n  return 1\n}\necho return\n",
			[]struct{ anchor, token, foreground string }{
				{"return 1", "return", "acc8b7"},
				{"echo return", "return", "acc8b7"},
			},
		},
	} {
		t.Run(example.language, func(t *testing.T) {
			palette := theme.New(theme.Dark)

			plain := text.Syntax(example.source, example.language, palette)
			if ansi.Strip(plain) != example.source {
				t.Fatalf("syntax changed source: %q", ansi.Strip(plain))
			}

			block, err := text.CodeBlock(example.source, example.language, 80, palette)
			if err != nil {
				t.Fatal(err)
			}

			for name, output := range map[string]string{"syntax": plain, "code block": block} {
				t.Run(name, func(t *testing.T) {
					rows := uv.NewStyledString(output).Lines(ansi.GraphemeWidth)
					for _, check := range example.checks {
						for _, cell := range markdownSpan(t, rows, check.anchor, check.token) {
							if got := markdownRGB(cell.Style.Fg); got != check.foreground {
								t.Errorf("%q in %q: foreground %s, want %s", check.token, check.anchor, got, check.foreground)
							}

							if check.foreground == "dda783" && cell.Style.Attrs&(uv.AttrBold|uv.AttrItalic) != 0 {
								t.Errorf("exit %q has emphasis attributes %d; want normal weight", check.token, cell.Style.Attrs)
							}
						}
					}
				})
			}
		})
	}
}

func TestSyntaxExitRespectsThemeAndNativeOverrides(t *testing.T) {
	const source = "func check() { return }"

	for _, mode := range []theme.Mode{theme.Dark, theme.Light, theme.Contrast} {
		palette := theme.New(mode)
		palette.Lexical.Exit = nil

		out, err := text.CodeBlock(source, "go", 80, palette)
		if err != nil {
			t.Fatal(err)
		}

		rows := uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
		keyword := markdownSpan(t, rows, source, "func")[0].Style
		exit := markdownSpan(t, rows, source, "return")[0].Style

		if markdownRGB(exit.Fg) != markdownRGB(keyword.Fg) || exit.Attrs != keyword.Attrs {
			t.Errorf("%s omitted exit role changed keyword styling: exit=%+v keyword=%+v", mode, exit, keyword)
		}
	}

	palette := theme.New(theme.Dark)
	palette.Lexical.Exit = lipgloss.Color("#123456")

	if out := text.Syntax(source, "go", palette); !strings.Contains(out, "38;2;18;52;86mreturn") {
		t.Fatalf("custom exit foreground missing: %q", out)
	}

	style, err := chroma.NewStyle("caller", chroma.StyleEntries{chroma.Keyword: "bold #abcdef"}) //nolint:exhaustive // A partial caller style must retain native keyword inheritance.
	if err != nil {
		t.Fatal(err)
	}

	out, err := text.CodeBlock(source, "go", 80, palette, text.MarkdownOptions{Syntax: style})
	if err != nil {
		t.Fatal(err)
	}

	rows := uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
	for _, cell := range markdownSpan(t, rows, source, "return") {
		if markdownRGB(cell.Style.Fg) != "abcdef" || cell.Style.Attrs&uv.AttrBold == 0 {
			t.Errorf("caller keyword style lost on return: %+v", cell.Style)
		}
	}
}
