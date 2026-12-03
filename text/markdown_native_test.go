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

	"charm.land/lipgloss/v2"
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
				{"Evidence", "Evidence", "dda783", "default", true, false, false},
				{"API", "API", "d7dfd9", "default", false, false, false},
				{"Current", "Current", "d7dfd9", "default", false, false, false},
				{"local retries = 3", "local", "acc8b7", "17231e", false, false, false},
				{"return retries", "return", "dda783", "17231e", false, false, false},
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

				var line string

				for _, cell := range row {
					line += cell.Content
					if strings.ContainsAny(cell.Content, "─│┼") && markdownRGB(cell.Style.Fg) == "dda783" {
						t.Error("table header foreground leaked into border geometry")
					}
				}

				if strings.Contains(line, "Evidence") {
					for _, cell := range markdownSpan(t, []uv.Line{row}, "Service", "Service") {
						if markdownRGB(cell.Style.Fg) != "dda783" || cell.Style.Attrs&uv.AttrBold == 0 {
							t.Error("first table header did not use its independent foreground")
						}
					}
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

func TestMarkdownTableHeaderPreservesNestedStylesAndGeometry(t *testing.T) {
	content := "| plainHeader `header_code` [link_header](https://example.com) **strong_header** *italic_header* |\n| --- |\n| bodyCell |\n"
	palette := theme.New(theme.Dark)
	palette.Markup.TableHeader = nil

	before, err := text.Markdown(content, 80, palette)
	if err != nil {
		t.Fatal(err)
	}

	after, err := text.Markdown(content, 80, theme.New(theme.Dark))
	if err != nil {
		t.Fatal(err)
	}

	oldRows := uv.NewStyledString(before).Lines(ansi.GraphemeWidth)
	rows := uv.NewStyledString(after).Lines(ansi.GraphemeWidth)

	if len(rows) != len(oldRows) {
		t.Fatal("header styling changed the table's height")
	}

	for y, row := range rows {
		if len(row) != len(oldRows[y]) {
			t.Fatalf("header styling changed row %d width", y)
		}

		var line string

		for _, cell := range row {
			line += cell.Content
		}

		start := strings.Index(line, "plainHeader")
		if start >= 0 {
			start = ansi.StringWidth(line[:start])
		}

		for x, cell := range row {
			previous := oldRows[y][x]
			if cell.Content != previous.Content || cell.Width != previous.Width {
				t.Fatalf("header styling changed content at row %d column %d", y, x)
			}

			if strings.TrimSpace(cell.Content) == "" || start >= 0 && x >= start && x < start+len("plainHeader") {
				continue
			}

			if !cell.Equal(&previous) {
				t.Errorf("header styling changed nested semantics/body/border at row %d column %d: %q", y, x, cell.Content)
			}
		}
	}

	for _, cell := range markdownSpan(t, rows, "plainHeader", "plainHeader") {
		if markdownRGB(cell.Style.Fg) != "dda783" || cell.Style.Attrs&uv.AttrBold == 0 {
			t.Error("plain header text lost its copper bold style")
		}
	}
}

func TestMarkdownTableHeaderOverrides(t *testing.T) {
	for _, example := range []struct {
		name, foreground, header, table, wantHeader, wantBody string
		native, clearColor, plain                             bool
	}{
		{name: "legacy foreground", foreground: "#123456", wantHeader: "123456", wantBody: "123456"},
		{name: "specific role", foreground: "#123456", header: "#abcdef", wantHeader: "abcdef", wantBody: "123456"},
		{name: "native table color", native: true, table: "#456789", wantHeader: "456789", wantBody: "456789"},
		{name: "native layout only", native: true, wantHeader: "dda783", wantBody: "d7dfd9"},
		{name: "native normal weight", native: true, plain: true, wantHeader: "dda783", wantBody: "d7dfd9"},
		{name: "native inherited color", native: true, clearColor: true, plain: true, wantHeader: "d7dfd9", wantBody: "d7dfd9"},
	} {
		t.Run(example.name, func(t *testing.T) {
			palette := theme.New(theme.Dark)
			if example.foreground != "" {
				palette.Foreground = lipgloss.Color(example.foreground)
			}

			if example.header != "" {
				palette.Markup.TableHeader = lipgloss.Color(example.header)
			}

			var options []text.MarkdownOptions

			if example.native {
				style := text.MarkdownStyles(palette)
				style.Document.Margin = new(uint(0))

				if example.table != "" {
					style.Table.Color = &example.table
				}

				if example.clearColor {
					style.Table.Color = nil
				}

				if example.plain {
					style.Table.Bold = new(false)
				}

				options = []text.MarkdownOptions{{Styles: &style}}
			}

			out, err := text.Markdown("| Header |\n| --- |\n| Body |\n", 40, palette, options...)
			if err != nil {
				t.Fatal(err)
			}

			rows := uv.NewStyledString(out).Lines(ansi.GraphemeWidth)
			for token, want := range map[string]string{"Header": example.wantHeader, "Body": example.wantBody} {
				for _, cell := range markdownSpan(t, rows, token, token) {
					if markdownRGB(cell.Style.Fg) != want {
						t.Errorf("%s foreground = %s, want %s", token, markdownRGB(cell.Style.Fg), want)
					}

					if token == "Header" && (cell.Style.Attrs&uv.AttrBold != 0) == example.plain {
						t.Error("header did not respect its native weight override")
					}
				}
			}
		})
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
