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

func TestSageSyntaxUsesSemanticRoles(t *testing.T) {
	const heredoc = `cat <<'LITERAL'
literal: $delay and ${delay} only
LITERAL
cat <<EXPANDED
expanded: $delay and ${delay} milliseconds
default: ${delay:-fallback}
escaped: \$delay milliseconds
EXPANDED
`

	heredocChecks := []struct{ anchor, token, foreground string }{
		{"literal: $delay and ${delay}", "$delay and ${delay}", "b7cb91"},
		{"expanded: $delay and", "$delay", "8fb9a8"},
		{"and ${delay} milliseconds", "milliseconds", "b7cb91"},
		{"expanded: $delay and ${", "${", "b7cb91"},
		{"expanded: $delay and ${delay}", "}", "b7cb91"},
		{"${delay} milliseconds", "delay", "8fb9a8"},
		{"default: ${delay:-fallback}", "delay", "8fb9a8"},
		{"default: ${delay:-fallback}", ":-fallback}", "b7cb91"},
		{`escaped: \$delay`, "$delay", "b7cb91"},
	}

	for _, example := range []struct {
		language, source string
		checks           []struct{ anchor, token, foreground string }
	}{
		{
			"python",
			"@dataclass(frozen=True)\ndef check(value):\n    try:\n        if value:\n            return value\n        raise ValueError(\"return throw raise\")\n    except ValueError:\n        for item in value:\n            if item:\n                break\n            continue\n    finally:\n        pass\n# return throw raise\nreturn_value = 1\nmessage = f\"retry {value}\\n\"\nlabel = \"{value} %s\"\n",
			[]struct{ anchor, token, foreground string }{
				{"@dataclass", "@dataclass", "8cc5cc"},
				{"return value", "return", "dda783"},
				{"raise ValueError", "raise", "dda783"},
				{"return value", "value", "d7dfd9"},
				{"raise ValueError", "ValueError", "b7bde3"},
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
				{"retry {value}", "retry", "b7cb91"},
				{"retry {value}", "{", "e8c88b"},
				{"retry {value}", "value", "d7dfd9"},
				{"retry {value}", "}", "e8c88b"},
				{`\n`, `\n`, "e8c88b"},
				{"\"{value} %s\"", "\"{value} %s\"", "b7cb91"},
			},
		},
		{
			"javascript",
			"function check(value) {\n  try { return (value); }\n  catch (error) { throw error; }\n  finally { value = 1; }\n}\nconst returnValue = \"return throw raise\";\n// return throw raise\nobject.return();\ngetObject().return();\nconst payload = {throw: 1};\nconst methods = { return() {}, throw(error) {} };\nclass Iterator { return = 1; throw = () => {}; }\nclass Fields { return; throw; }\n",
			[]struct{ anchor, token, foreground string }{
				{"return (value)", "return", "acc8b7"},
				{"throw error", "throw", "acc8b7"},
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
				{"return = 1", "return", "acc8b7"},
				{"throw = ()", "throw", "acc8b7"},
				{"return; throw;", "return", "acc8b7"},
				{"return; throw;", "throw", "acc8b7"},
			},
		},
		{
			"ruby",
			"def check(value)\n  raise Error if value\n  return value\nend\nobject.raise\n:raise\nmessage = \"retry #{value}\\n\"\nshort = \"#@value #$value\"\n",
			[]struct{ anchor, token, foreground string }{
				{"raise Error", "raise", "dda783"},
				{"return value", "return", "dda783"},
				{"raise Error if value", "if", "acc8b7"},
				{"object.raise", "raise", "d7dfd9"},
				{":raise", "raise", "b7cb91"},
				{"retry #{value}", "retry", "b7cb91"},
				{"retry #{value}", "#{", "e8c88b"},
				{"retry #{value}", "value", "d7dfd9"},
				{"retry #{value}", "}", "e8c88b"},
				{`\n`, `\n`, "e8c88b"},
				{"#@value #$value", "#@value #$value", "b7cb91"},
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
		{"bash", heredoc, heredocChecks},
		{"zsh", heredoc, heredocChecks},
		{
			"bash",
			"check() {\n  return 1\n}\necho return\necho $HOME ${USER}\necho --return\nprintf café; check check\nvalue=$(echo $(echo inner))\nprintf '$(return)'\n# return 2\n",
			[]struct{ anchor, token, foreground string }{
				{"return 1", "return", "dda783"},
				{"echo return", "return", "acc8b7"},
				{"echo $HOME", "$HOME", "8fb9a8"},
				{"${USER}", "${", "8fb9a8"},
				{"${USER}", "USER", "8fb9a8"},
				{"${USER}", "}", "8fb9a8"},
				{"--return", "--return", "d7dfd9"},
				{"check() {", "check", "8cc5cc"},
				{"café; check", "check", "8cc5cc"},
				{"check check", " check", "d7dfd9"},
				{"value=$(echo", "$(", "e8c88b"},
				{"echo $(echo", "$(", "e8c88b"},
				{"inner))", "))", "e8c88b"},
				{"'$(return)'", "$(return)", "b7cb91"},
				{"# return 2", "return", "9cab9f"},
			},
		},
		{
			"sample.zsh",
			"function named-helper second-helper { return 0; }\nmessage=${(q)value}\nprint -r -- '${(q)value}'\nnamed-helper \"$message\"\ncat <<END\nflagged: ${(q)value}\nEND\n",
			[]struct{ anchor, token, foreground string }{
				{"function named-helper", "named-helper", "8cc5cc"},
				{"second-helper {", "second-helper", "8cc5cc"},
				{"return 0", "return", "dda783"},
				{"message=${(q)value}", "value", "8fb9a8"},
				{"message=${(q)value}", "(q)", "d7dfd9"},
				{"'${(q)value}'", "value", "b7cb91"},
				{"named-helper \"$message\"", "named-helper", "8cc5cc"},
				{"flagged: ${(q)value}", "value", "8fb9a8"},
				{"flagged: ${(q)value}", "(q)", "b7cb91"},
			},
		},
		{
			"bash",
			"if broken; then\n  return 1\n",
			[]struct{ anchor, token, foreground string }{
				{"return 1", "return", "acc8b7"},
			},
		},
		{
			"typescript",
			"type Result = string | number;\nconst value = `retry in ${attempt}ms`;\nclass Iterator { return<T>(value: T) { return value; } }\n",
			[]struct{ anchor, token, foreground string }{
				{"type Result", "type", "acc8b7"},
				{"string | number", "string", "b7bde3"},
				{"string | number", "|", "d7dfd9"},
				{"retry in ${attempt}ms", "retry in ", "b7cb91"},
				{"${attempt}", "${", "e8c88b"},
				{"${attempt}", "attempt", "d7dfd9"},
				{"${attempt}", "}", "e8c88b"},
				{"${attempt}ms", "ms", "b7cb91"},
				{"return<T>", "return", "acc8b7"},
				{"return value", "return", "dda783"},
			},
		},
		{
			"rust",
			"#[derive(Debug)]\nstruct Policy<'a> { value: &'a str }\nfn check(value: &'static str) -> &'_ str {\n    'outer: loop { break 'outer; }\n    let label = \"'a #[other]\";\n    format!(\"{value:#?} {}\\n\", value);\n}\n",
			[]struct{ anchor, token, foreground string }{
				{"#[derive(Debug)]", "#[derive(Debug)]", "d7dfd9"},
				{"struct Policy", "Policy", "b7bde3"},
				{"Policy<'a>", "'a", "d7dfd9"},
				{"fn check", "fn", "acc8b7"},
				{"fn check", "check", "8cc5cc"},
				{"&'static str", "'static", "b7bde3"},
				{"&'_ str", "'_", "b7bde3"},
				{"'outer: loop", "'outer", "d7dfd9"},
				{"break 'outer", "'outer", "d7dfd9"},
				{"'a #[other]", "'a #[other]", "b7cb91"},
				{"{value:#?} {}", "{value:#?}", "b7cb91"},
				{"{value:#?} {}", "{}", "b7cb91"},
				{`\n`, `\n`, "e8c88b"},
			},
		},
		{
			"mjs",
			"class Iterator { return = 1; }\n",
			[]struct{ anchor, token, foreground string }{
				{"return = 1", "return", "acc8b7"},
			},
		},
		{
			"example.py",
			"def value():\n    return 1\n",
			[]struct{ anchor, token, foreground string }{
				{"return 1", "return", "dda783"},
			},
		},
		{
			"html",
			"<div data-label=\"@dataclass {value}\">return</div>\n<script>class Iterator { return = 1; }</script>\n",
			[]struct{ anchor, token, foreground string }{
				{"data-label=", "data-label", "8fb9a8"},
				{"@dataclass {value}", "@dataclass {value}", "b7cb91"},
				{"return = 1", "return", "acc8b7"},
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

							if cell.Style.Attrs&(uv.AttrBold|uv.AttrItalic) != 0 {
								t.Errorf("code %q has emphasis attributes %d; want regular roman", check.token, cell.Style.Attrs)
							}
						}
					}
				})
			}
		})
	}
}

func TestSyntaxExitRespectsThemeAndNativeOverrides(t *testing.T) {
	const source = "func check() { return } // note"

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
		comment := markdownSpan(t, rows, source, "// note")[0].Style

		if markdownRGB(exit.Fg) != markdownRGB(keyword.Fg) || exit.Attrs != keyword.Attrs {
			t.Errorf("%s omitted exit role changed keyword styling: exit=%+v keyword=%+v", mode, exit, keyword)
		}

		if (keyword.Attrs&uv.AttrBold != 0) != (mode != theme.Dark) ||
			(comment.Attrs&uv.AttrItalic != 0) != (mode != theme.Dark) {
			t.Errorf("%s native keyword/comment emphasis changed: keyword=%+v comment=%+v", mode, keyword, comment)
		}
	}

	palette := theme.New(theme.Dark)
	palette.Lexical.Exit = lipgloss.Color("#123456")

	if out := text.Syntax(source+"\n", "go", palette); !strings.Contains(out, "38;2;18;52;86mreturn") {
		t.Fatalf("custom exit foreground missing: %q", out)
	}

	style, err := chroma.NewStyle("caller", chroma.StyleEntries{ //nolint:exhaustive // A partial caller style must retain native token inheritance.
		chroma.Keyword: "bold #abcdef", chroma.Comment: "italic #fedcba",
		chroma.NameAttribute: "bold #abcdef", chroma.CommentPreproc: "italic #fedcba",
		chroma.LiteralStringInterpol: "bold #abcdef",
	})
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

	for _, cell := range markdownSpan(t, rows, source, "// note") {
		if markdownRGB(cell.Style.Fg) != "fedcba" || cell.Style.Attrs&uv.AttrItalic == 0 {
			t.Errorf("caller comment style lost: %+v", cell.Style)
		}
	}

	out, err = text.CodeBlock("#[derive(Debug)]\nstruct Value<'a>;\nformat!(\"{value}\");", "rust", 80, palette, text.MarkdownOptions{Syntax: style})
	if err != nil {
		t.Fatal(err)
	}

	rows = uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
	for _, cell := range markdownSpan(t, rows, "Value<'a>", "'a") {
		if markdownRGB(cell.Style.Fg) != "abcdef" || cell.Style.Attrs&uv.AttrBold == 0 {
			t.Errorf("caller native attribute style lost: %+v", cell.Style)
		}
	}

	for _, cell := range markdownSpan(t, rows, "#[derive(Debug)]", "derive(Debug)") {
		if markdownRGB(cell.Style.Fg) != "fedcba" || cell.Style.Attrs&uv.AttrItalic == 0 {
			t.Errorf("caller native preprocessor style lost: %+v", cell.Style)
		}
	}

	for _, cell := range markdownSpan(t, rows, "{value}", "{value}") {
		if markdownRGB(cell.Style.Fg) != "abcdef" || cell.Style.Attrs&uv.AttrBold == 0 {
			t.Errorf("caller native interpolation style lost: %+v", cell.Style)
		}
	}
}

func TestShellSourceContextRetainsCallerStyle(t *testing.T) {
	style, err := chroma.NewStyle("caller", chroma.StyleEntries{ //nolint:exhaustive // The caller supplies only the native roles they use.
		chroma.Keyword: "bold #abcdef", chroma.LiteralStringInterpol: "#fedcba",
	})
	if err != nil {
		t.Fatal(err)
	}

	const source = "value=$(echo hi); return 0"

	block, err := text.CodeBlock(source, "bash", 80, theme.New(theme.Dark), text.MarkdownOptions{Syntax: style})
	if err != nil {
		t.Fatal(err)
	}

	rows := uv.NewStyledString(block).Lines(ansi.GraphemeWidth)
	for _, anchor := range []string{"$(", ")", "return"} {
		for _, cell := range markdownSpan(t, rows, source, anchor) {
			if markdownRGB(cell.Style.Fg) != "abcdef" || cell.Style.Attrs&uv.AttrBold == 0 {
				t.Errorf("native keyword style lost at %q: %+v", anchor, cell.Style)
			}
		}
	}
}

func TestSyntaxBoundaryRolesRetainPartialThemeFallbacks(t *testing.T) {
	palette := theme.New(theme.Dark)
	palette.Lexical.Escape = nil
	palette.Lexical.Interpolation = nil
	palette.Lexical.Annotation = nil
	palette.Lexical.Lifetime = nil
	palette.Lexical.Symbol = nil
	palette.Lexical.Special = lipgloss.Color("#123456")

	for _, example := range []struct{ language, source, token, foreground string }{
		{"python", "@dataclass", "@dataclass", "123456"},
		{"python", `message = f"{value}\n"`, "{", "123456"},
		{"python", `message = f"{value}\n"`, `\n`, "123456"},
		{"ruby", ":ready", ":ready", "b7cb91"},
		{"rust", "#[derive(Debug)]", "derive(Debug)", "123456"},
		{"rust", "fn value() -> &'static str {}", "'static", "d7dfd9"},
		{"rust", `format!("{value}")`, "{value}", "b7cb91"},
	} {
		out, err := text.CodeBlock(example.source, example.language, 80, palette)
		if err != nil {
			t.Fatal(err)
		}

		rows := uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
		for _, cell := range markdownSpan(t, rows, example.source, example.token) {
			if got := markdownRGB(cell.Style.Fg); got != example.foreground {
				t.Errorf("%s %q fallback foreground %s, want %s", example.language, example.token, got, example.foreground)
			}
		}
	}
}
