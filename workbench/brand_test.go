package workbench

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/lanej/charmed/theme"
)

func TestBrandTokensAreDerivedFromNativeTheme(t *testing.T) {
	native := theme.New(theme.Dark)
	brand := newBrandPalette(native)
	css := brand.style()

	for _, want := range []string{
		"--bg:" + colorHex(native.Background),
		"--surface:" + colorHex(native.Surface),
		"--text:" + colorHex(native.Foreground),
		"--muted:" + colorHex(native.Muted),
		"--line:" + colorHex(native.BorderStyle(false).GetForeground()),
		"--control-line:" + colorHex(native.Border),
		"--accent:" + colorHex(native.Accent),
		"--focus:" + colorHex(native.FocusBorder),
		"--selection:" + colorHex(native.SelectionBackground),
		"--selection-text:" + colorHex(native.SelectionForeground),
		"--success:" + colorHex(native.Success),
		"--info:" + colorHex(native.Info),
		"--warning:" + colorHex(native.Warning),
		"--danger:" + colorHex(native.Danger),
		"--syntax-keyword:" + colorHex(native.Syntax.Keyword),
		"--syntax-exit:" + colorHex(native.Lexical.Exit),
		"--syntax-name:" + colorHex(native.Syntax.Name),
		"--syntax-string:" + colorHex(native.Syntax.String),
		"--syntax-number:" + colorHex(native.Syntax.Number),
		"--syntax-comment:" + colorHex(native.Syntax.Comment),
		"--syntax-function:" + colorHex(native.Lexical.Function),
		"--syntax-type:" + colorHex(native.Lexical.Type),
		"--syntax-operator:" + colorHex(native.Lexical.Operator),
		"--syntax-false:" + colorHex(native.Lexical.BooleanFalse),
		"--tab-active-fg:" + colorHex(native.Tabs.ActiveForeground),
		"--tab-active-bg:" + colorHex(native.Tabs.ActiveBackground),
		"--tab-inactive-fg:" + colorHex(native.Tabs.InactiveForeground),
		"--tab-inactive-bg:" + colorHex(native.Tabs.InactiveBackground),
		"--series-0:" + colorHex(native.SeriesColor(0)),
		"--series-1:" + colorHex(native.SeriesColor(1)),
	} {
		if !strings.Contains(css, want+";") {
			t.Errorf("generated CSS missing canonical theme token %q", want)
		}
	}
}

func TestStylesheetDoesNotOwnItsOwnColorPalette(t *testing.T) {
	css, err := os.ReadFile("site/style.css")
	if err != nil {
		t.Fatal(err)
	}

	if regexp.MustCompile(`#[0-9a-fA-F]{6}\b`).Match(css) {
		t.Fatal("site stylesheet contains hardcoded hex values; use theme semantic tokens")
	}
}
