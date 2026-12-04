package text_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lanej/charmed/text"
	"github.com/lanej/charmed/theme"
)

var documentFrame string

func BenchmarkMarkdown(b *testing.B) {
	for _, size := range []int{1024, 16384, 262144} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			source := "# Prepared document\n\n" + strings.Repeat("Paragraph with **emphasis** and `code`.\n\n", size/40)

			document, err := text.PrepareMarkdown(source, theme.New(theme.Dark))
			if err != nil {
				b.Fatal(err)
			}

			b.Run("width", func(b *testing.B) {
				b.ReportAllocs()

				i := 0
				for b.Loop() {
					documentFrame, err = document.Render(60 + i%2*20)
					if err != nil {
						b.Fatal(err)
					}

					i++
				}
			})
		})
	}
}

func BenchmarkSyntaxTrivia(b *testing.B) {
	for _, example := range []struct{ language, comment, before, after string }{
		{"python", "# source context\n", "before = True\n", "after = False\n"},
		{"typescript", "// source context\n", "const before = true;\n", "const after = false;\n"},
		{"toml", "# source context\n", "before = true\n", "after = false\n"},
	} {
		for _, lines := range []int{1024, 8192} {
			b.Run(fmt.Sprintf("%s/%d", example.language, lines), func(b *testing.B) {
				source := example.before + strings.Repeat(example.comment, lines) + example.after
				palette := theme.New(theme.Dark)

				b.Run("syntax", func(b *testing.B) {
					b.SetBytes(int64(len(source)))
					b.ReportAllocs()

					for b.Loop() {
						documentFrame = text.Syntax(source, example.language, palette)
					}
				})
				b.Run("codeblock", func(b *testing.B) {
					b.SetBytes(int64(len(source)))
					b.ReportAllocs()

					for b.Loop() {
						var err error

						documentFrame, err = text.CodeBlock(source, example.language, 80, palette)
						if err != nil {
							b.Fatal(err)
						}
					}
				})
			})
		}
	}
}
