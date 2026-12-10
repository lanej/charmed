package text_test

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/text"
	"github.com/lanej/charmed/theme"
)

func TestSyntaxSourceContexts(t *testing.T) {
	for _, example := range []struct {
		language, source string
		checks           []struct{ anchor, token, foreground string }
	}{
		{
			"toml",
			"[service.\"worker\"]\n\"return\" = true\npath = \"a\\nnext\"\nraw = 'a\\nnext'\nitems = [\n  [\"first\", \"second\"]\n]\n[[service.rules]]\n123 = false\n# [return] \\\\n\n",
			[]struct{ anchor, token, foreground string }{
				{`[service."worker"]`, "service", "acc8b7"},
				{`[service."worker"]`, "worker", "acc8b7"},
				{`[service."worker"]`, "[", "d7dfd9"},
				{"\"return\" =", "return", "8fb9a8"},
				{"\"return\" = true", "true", "95b5d3"},
				{`path = "a\nnext"`, `\n`, "e8c88b"},
				{`path = "a\nnext"`, "next", "b7cb91"},
				{`raw = 'a\nnext'`, `\n`, "b7cb91"},
				{"[\"first\",", "first", "b7cb91"},
				{"[[service.rules]]", "rules", "acc8b7"},
				{"123 = false", "123", "8fb9a8"},
				{"# [return]", "return", "9cab9f"},
			},
		},
		{
			"yaml",
			"name: studio\nabsent: ~\nquoted: \"~\"\n\"return\": true\n'it''s': true\ndefaults: &defaults\n  ready: true\ncopy: *defaults\ntyped: !!str \"hello\"\npath: \"a\\nnext\"\nraw: 'a\\nnext'\nnote: |\n  ordinary text\nafter: false\n# &defaults !!str \\\\n\n",
			[]struct{ anchor, token, foreground string }{
				{"name: studio", "studio", "b7cb91"},
				{"absent: ~", "~", "b2bdb5"},
				{`quoted: "~"`, "~", "b7cb91"},
				{"\"return\":", "return", "8fb9a8"},
				{"'it''s':", "it''s", "8fb9a8"},
				{"defaults: &defaults", "&", "d7dfd9"},
				{"copy: *defaults", "defaults", "8fb9a8"},
				{"copy: *defaults", "*", "d7dfd9"},
				{"typed: !!str", "!!str", "b7bde3"},
				{`typed: !!str "hello"`, "hello", "b7cb91"},
				{`path: "a\nnext"`, `\n`, "e8c88b"},
				{`path: "a\nnext"`, "next", "b7cb91"},
				{`raw: 'a\nnext'`, `\n`, "b7cb91"},
				{"after: false", "false", "c4b2d9"},
				{"# &defaults !!str", "!!str", "9cab9f"},
			},
		},
		{
			"python",
			"def describe(policy: Policy, count: int) -> str:\n    return remaining(count)\nraise ValueError(\"remaining(count) int\")\n# remaining(count) int\nPolicy = 3\nresult = value\n(argument)\nother = item # next expression\n(argument)\ngrouped = (compute\n(argument))\ncontinued = calculate \\\n(argument)\n",
			[]struct{ anchor, token, foreground string }{
				{"def describe", "describe", "8cc5cc"},
				{"count: int", "int", "b7bde3"},
				{"-> str", "str", "b7bde3"},
				{"return remaining", "remaining", "8cc5cc"},
				{"return remaining(count)", "count", "d7dfd9"},
				{"raise ValueError", "ValueError", "b7bde3"},
				{"\"remaining(count) int\"", "remaining", "b7cb91"},
				{"# remaining(count)", "remaining", "9cab9f"},
				// Chroma does not distinguish annotation names from ordinary identifiers.
				{"policy: Policy", "Policy", "d7dfd9"},
				{"Policy = 3", "Policy", "d7dfd9"},
				{"result = value", "value", "d7dfd9"},
				{"other = item", "item", "d7dfd9"},
				{"grouped = (compute", "compute", "8cc5cc"},
				{"continued = calculate", "calculate", "8cc5cc"},
			},
		},
		{
			"typescript",
			"function decide(value: boolean) {\n  if (value) return delay(value);\n  throw new Error(\"return throw\");\n}\nfunction negate(value: boolean) { return !value; }\nfunction fail(value: boolean) { throw !value; }\nobject.return();\ngetObject().throw(error);\nconst payload = {return: 1, throw: true, enabled: true, disabled: false, timeout: null};\nconst methods = { return() {}, throw(error) {} };\nclass Iterator { return<T>(value: T) { return value; } }\nclass Fields { return; throw; }\nclass Typed { return!: boolean; throw?: boolean; }\nclass Bare {\n  return\n  method() {}\n}\nconst message = \"return throw\\n\";\n// return throw delay(value)\n" +
				"class Private {\n  #return() {}\n  #throw() {}\n  use() {\n    this.#return();\n    this.#throw();\n  }\n  has(value: object) { return #return in value; }\n}\n" +
				"const unicode = \"\\u{1F600} \\u{10ffff} \\u{00000041}\";\nconst singleUnicode = '\\u{41}';\n" +
				"const escapedUnicode = \"\\\\u{1F600}\";\nconst invalidUnicode = \"\\u{} \\u{110000} \\u{1g} \\u{41\";\n",
			[]struct{ anchor, token, foreground string }{
				{"function decide", "decide", "8cc5cc"},
				{"return delay", "return", "dda783"},
				{"return delay", "delay", "8cc5cc"},
				{"return delay(value)", "value", "d7dfd9"},
				{"throw new Error", "throw", "dda783"},
				{"throw new Error", "Error", "b7bde3"},
				{"return !value", "return", "dda783"},
				{"throw !value", "throw", "dda783"},
				{"object.return", "return", "8fb9a8"},
				{"getObject().throw", "throw", "8fb9a8"},
				{"{return: 1", "return", "8fb9a8"},
				{"throw: true", "throw", "8fb9a8"},
				{"enabled: true", "true", "95b5d3"},
				{"disabled: false", "false", "c4b2d9"},
				{"timeout: null", "null", "b2bdb5"},
				{"const methods = { return() {}", "return", "acc8b7"},
				{"throw(error) {}", "throw", "acc8b7"},
				{"return<T>", "return", "acc8b7"},
				{"return value", "return", "dda783"},
				{"return; throw;", "return", "acc8b7"},
				{"return; throw;", "throw", "acc8b7"},
				{"return!: boolean", "return", "8fb9a8"},
				{"throw?: boolean", "throw", "8fb9a8"},
				{"  return", "return", "acc8b7"},
				{`const message = "return throw\n"`, "return", "b7cb91"},
				{`const message = "return throw\n"`, `\n`, "e8c88b"},
				{"// return throw delay(value)", "delay", "9cab9f"},
				{"#return() {}", "return", "8fb9a8"},
				{"#throw() {}", "throw", "8fb9a8"},
				{"this.#return()", "return", "8fb9a8"},
				{"this.#throw()", "throw", "8fb9a8"},
				{"return #return in value", "return", "dda783"},
				{"#return in value", "return", "8fb9a8"},
				{`unicode = "\u{1F600}`, `\u{1F600}`, "e8c88b"},
				{`\u{10ffff}`, `\u{10ffff}`, "e8c88b"},
				{`\u{00000041}`, `\u{00000041}`, "e8c88b"},
				{`singleUnicode = '\u{41}'`, `\u{41}`, "e8c88b"},
				{`escapedUnicode = "\\u{1F600}"`, `\\`, "e8c88b"},
				{`escapedUnicode = "\\u{1F600}"`, `u{1F600}`, "b7cb91"},
				{`\u{}`, `\u{}`, "b7cb91"},
				{`\u{110000}`, `\u{110000}`, "b7cb91"},
				{`\u{1g}`, `\u{1g}`, "b7cb91"},
				{`\u{41"`, `\u{41`, "b7cb91"},
			},
		},
	} {
		t.Run(example.language, func(t *testing.T) {
			palette := theme.New(theme.Dark)
			syntax := text.Syntax(example.source, example.language, palette)

			if ansi.Strip(syntax) != example.source {
				t.Fatalf("syntax changed source: %q", ansi.Strip(syntax))
			}

			block, err := text.CodeBlock(example.source, example.language, 112, palette)
			if err != nil {
				t.Fatal(err)
			}

			for name, output := range map[string]string{"syntax": syntax, "codeblock": block} {
				t.Run(name, func(t *testing.T) {
					rows := uv.NewStyledString(output).Lines(ansi.GraphemeWidth)
					for _, check := range example.checks {
						for _, cell := range markdownSpan(t, rows, check.anchor, check.token) {
							if got := markdownRGB(cell.Style.Fg); got != check.foreground {
								t.Errorf("%q in %q: foreground %s, want %s", check.token, check.anchor, got, check.foreground)
							}

							if cell.Style.Attrs&(uv.AttrBold|uv.AttrItalic) != 0 {
								t.Errorf("%q in %q has emphasis: %d", check.token, check.anchor, cell.Style.Attrs)
							}
						}
					}
				})
			}
		})
	}
}

func TestSyntaxContextRetainsPartialNativeStyles(t *testing.T) {
	style, err := chroma.NewStyle("caller", chroma.StyleEntries{ //nolint:exhaustive // Partial caller styles retain native inheritance.
		chroma.NameTag: "bold #abcdef", chroma.NameOther: "bold #abcdef",
		chroma.LiteralString: "italic #fedcba", chroma.CommentPreproc: "bold #123456",
		chroma.Keyword: "bold #654321",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, example := range []struct{ language, source, token, foreground string }{
		{"yaml", `"name": "next\n"`, `"name":`, "abcdef"},
		{"yaml", `typed: !!str "hello"`, "!!str", "123456"},
		{"toml", `[service]`, "service", "abcdef"},
		{"toml", `name = "next\n"`, `\n`, "fedcba"},
		{"typescript", `const value = "\u{1F600}";`, `\u{1F600}`, "fedcba"},
		{"typescript", `this.#return();`, "return", "654321"},
	} {
		output, err := text.CodeBlock(example.source, example.language, 80, theme.New(theme.Dark), text.MarkdownOptions{Syntax: style})
		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(ansi.Strip(output), example.source) {
			t.Fatalf("partial native style changed source: %q", ansi.Strip(output))
		}

		rows := uv.NewStyledString(output).Lines(ansi.GraphemeWidth)
		for _, cell := range markdownSpan(t, rows, example.source, example.token) {
			if got := markdownRGB(cell.Style.Fg); got != example.foreground {
				t.Errorf("%s %q: native foreground %s, want %s", example.language, example.token, got, example.foreground)
			}
		}
	}
}
