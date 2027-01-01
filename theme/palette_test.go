package theme_test

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/lanej/charmed/theme"
)

func TestConfiguredPalettePreservesSemanticInheritance(t *testing.T) {
	config := theme.PaletteConfig{
		Roles: map[string]string{
			"accent": "#6699CC", "border": "#546578", "border.passive": "#121314",
			"syntax.keyword": "#116655", "status.success": "#94C588",
		},
		Swatches: map[string]string{"cyan": "#3377AA"},
		Series:   []string{"#446688"},
	}

	palette, err := theme.NewDark(config)
	if err != nil {
		t.Fatal(err)
	}

	config.Roles["accent"] = "#000000"
	config.Series[0] = "#FFFFFF"

	for _, entry := range []struct {
		label string
		got   color.Color
		want  string
	}{
		{"heading inherits configured accent", palette.Heading().GetForeground(), "#6699CC"},
		{"passive frame", palette.BorderStyle(false).GetForeground(), "#121314"},
		{"native syntax", palette.Syntax.Keyword, "#116655"},
		{"HTTP method swatch", palette.HTTP.Read, "#3377AA"},
		{"categorical scale", palette.SeriesColor(0), "#446688"},
		{"omitted surface", palette.Background, "#0D1513"},
		{"independent built-in preset", theme.New(theme.Dark).Accent, "#ACC8B7"},
	} {
		if entry.got == nil || color.NRGBAModel.Convert(entry.got) != color.NRGBAModel.Convert(lipgloss.Color(entry.want)) {
			t.Errorf("%s = %v, want %s", entry.label, entry.got, entry.want)
		}
	}

	palette.Border = lipgloss.Color("#778899")
	if got := palette.BorderStyle(false).GetForeground(); color.NRGBAModel.Convert(got) != color.NRGBAModel.Convert(palette.Border) {
		t.Errorf("changed base border = %v, want %v", got, palette.Border)
	}
}
