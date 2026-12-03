package text_test

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/text"
	"github.com/lanej/charmed/theme"
)

// Shared source specimen: lanej/dotfiles design-system/fixtures/languages/review.md.
//
//go:embed testdata/native-markdown.md
var nativeMarkdownFixture string

// These expectations describe visible output, independently of the adapter's
// generated style configuration. A matching RGB elsewhere cannot satisfy them.
func TestSageMarkdownNative(t *testing.T) {
	for _, width := range []int{80, 40} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			out, err := text.Markdown(nativeMarkdownFixture, width, theme.New(theme.Dark))
			if err != nil {
				t.Fatal(err)
			}

			rows := uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
			writeMarkdownEvidence(t, width, out, rows)

			for _, want := range []struct {
				anchor, token, fg, bg string
				bold, italic, link    bool
			}{
				{"Service architecture", "Service architecture", "acc8b7", "default", true, false, false},
				{"Release checklist", "Release checklist", "acc8b7", "default", true, false, false},
				{"Separate policy", "Separate policy", "d7dfd9", "default", false, false, false},
				{"Decision:", "Decision:", "d89dae", "default", true, false, false},
				{"runbook", "runbook", "95b5d3", "default", false, false, true},
				{"https://example.com/docs", "https://example.com/docs", "a3b1a7", "default", false, false, false},
				{"retry_budget", "retry_budget", "b7cb91", "17231e", false, false, false},
				{"context", "context", "d7dfd9", "default", false, true, false},
				{"• Verify", "•", "e8c88b", "default", false, false, false},
				{"Verify the release inputs.", "Verify the release inputs.", "d7dfd9", "default", false, false, false},
				{"Implementation", "Implementation", "9cab9f", "default", false, false, false},
				{"local retries = 3", "local", "95b5d3", "17231e", true, false, false},
				{"local retries = 3", "retries", "d7dfd9", "17231e", false, false, false},
				{"local retries = 3", "3", "c4b2d9", "17231e", false, false, false},
			} {
				for _, cell := range markdownSpan(t, rows, want.anchor, want.token) {
					style := cell.Style
					if markdownRGB(style.Fg) != want.fg || markdownRGB(style.Bg) != want.bg ||
						(style.Attrs&uv.AttrBold != 0) != want.bold ||
						(style.Attrs&uv.AttrItalic != 0) != want.italic ||
						(style.Underline != uv.UnderlineNone) != want.link || style.Attrs&uv.AttrReverse != 0 {
						t.Errorf("%q token %q cell %q: fg=%s bg=%s attrs=%d underline=%d; want %+v", want.anchor, want.token, cell.Content, markdownRGB(style.Fg), markdownRGB(style.Bg), style.Attrs, style.Underline, want)
						break
					}
				}
			}

			for _, row := range rows {
				if len(row) > width {
					t.Errorf("native row occupies %d cells at width %d", len(row), width)
				}
			}

			for _, anchor := range []string{"Evidence", "Current", "Configure", "deployment.", "failures.", "return retries"} {
				markdownSpan(t, rows, anchor, anchor)
			}

			for _, cell := range markdownSpan(t, rows, "runbook", "runbook") {
				if cell.Link.URL != "https://example.com/docs" {
					t.Errorf("link label lost its OSC 8 destination: %q", cell.Link.URL)
				}
			}
		})
	}
}

func TestMarkdownReferenceRetainsLabelEmphasis(t *testing.T) {
	for _, example := range []struct {
		source string
		attrs  uint8
	}{
		{"[**runbook**](https://example.com)", uv.AttrBold},
		{"[*runbook*](https://example.com)", uv.AttrItalic},
	} {
		out, err := text.Markdown(example.source, 80, theme.New(theme.Dark))
		if err != nil {
			t.Fatal(err)
		}

		rows := uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
		for _, cell := range markdownSpan(t, rows, "runbook", "runbook") {
			if cell.Style.Attrs&example.attrs == 0 || cell.Style.Underline == uv.UnderlineNone || markdownRGB(cell.Style.Fg) != "95b5d3" {
				t.Fatalf("%s lost the reference color, underline or explicit label emphasis", example.source)
			}
		}
	}
}

func markdownSpan(t *testing.T, rows []uv.Line, anchor, token string) []uv.Cell {
	t.Helper()

	var found []uv.Cell

	count := 0

	for _, row := range rows {
		var line string

		for _, cell := range row {
			line += cell.Content
		}

		start := strings.Index(line, anchor)
		if start < 0 {
			continue
		}

		count += strings.Count(line, anchor)
		start += strings.Index(anchor, token)
		end, offset := start+len(token), 0

		for _, cell := range row {
			if offset >= start && offset < end && strings.TrimSpace(cell.Content) != "" {
				found = append(found, cell)
			}

			offset += len(cell.Content)
		}
	}

	if count != 1 || len(found) == 0 {
		t.Fatalf("expected one visible %q with token %q; got %d anchors and %d cells", anchor, token, count, len(found))
	}

	return found
}

func markdownRGB(value color.Color) string {
	if value == nil {
		return "default"
	}

	r, g, b, _ := value.RGBA()

	return fmt.Sprintf("%02x%02x%02x", r>>8, g>>8, b>>8)
}

func writeMarkdownEvidence(t *testing.T, width int, out string, rows []uv.Line) {
	t.Helper()

	if os.Getenv("CHARMED_MARKDOWN_REVIEW") != "1" {
		return
	}

	const directory = ".cache/markdown-review"

	if err := os.MkdirAll(directory, 0o750); err != nil {
		t.Fatal(err)
	}

	columns := width
	for _, row := range rows {
		columns = max(columns, len(row))
	}

	grid := make([][]map[string]any, len(rows))
	for y, row := range rows {
		grid[y] = make([]map[string]any, columns)
		for x := range columns {
			cell := uv.EmptyCell
			if x < len(row) {
				cell = row[x]
			}

			grid[y][x] = map[string]any{
				"data": cell.Content, "fg": markdownRGB(cell.Style.Fg), "bg": markdownRGB(cell.Style.Bg),
				"bold": cell.Style.Attrs&uv.AttrBold != 0, "italics": cell.Style.Attrs&uv.AttrItalic != 0,
				"underscore": cell.Style.Underline != uv.UnderlineNone, "reverse": cell.Style.Attrs&uv.AttrReverse != 0,
				"link_url": cell.Link.URL,
			}
		}
	}

	encoded, err := json.MarshalIndent(grid, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	base := filepath.Join(directory, fmt.Sprintf("charmed-code-markdown-%d", width))
	for suffix, data := range map[string][]byte{".ansi": []byte(out), ".grid.json": encoded, ".md": []byte(nativeMarkdownFixture)} {
		if err := os.WriteFile(base+suffix, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
