package chart_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/attention"
	"github.com/lanej/charmed/chart"
	"github.com/lanej/charmed/feedback"
	"github.com/lanej/charmed/theme"
)

func TestAttentionBoundaryMarksAndLegend(t *testing.T) {
	t.Parallel()

	ascii := theme.New(theme.Dark)
	ascii.ASCII = true

	for _, specimen := range []struct {
		name          string
		palette       theme.Theme
		warn, failure rune
	}{
		{"Unicode color", theme.New(theme.Dark), '│', '│'},
		{"ASCII color", ascii, '|', '|'},
		{"Monochrome", theme.New(theme.Mono), 'W', 'E'},
	} {
		t.Run(specimen.name, func(t *testing.T) {
			t.Parallel()

			palette := specimen.palette
			selected := 90.0
			options := chart.BandOptions{Min: 0, Max: 100, Center: 50, Selected: &selected, Markers: []chart.BandMarker{
				chart.AttentionBoundary(20, attention.Warn, "warning boundary", palette),
				chart.AttentionBoundary(30, attention.Error, "error boundary", palette),
			}}

			band := chart.IntervalBand(options, 101, palette)
			plain := []rune(ansi.Strip(band))

			if len(plain) != 101 || plain[20] != specimen.warn || plain[30] != specimen.failure || plain[50] != '|' || plain[90] != 'X' {
				t.Fatalf("incorrect boundary or observation placement: %q", string(plain))
			}

			legend := options.Legend(80, palette)

			for _, key := range []string{
				feedback.AttentionStyle(attention.Warn, palette).Render(string(specimen.warn)),
				feedback.AttentionStyle(attention.Error, palette).Render(string(specimen.failure)),
			} {
				if !strings.Contains(band, key) || !strings.Contains(legend, key) {
					t.Errorf("plot and legend disagree on boundary style %q", key)
				}
			}

			for _, label := range []string{string(specimen.warn) + " warning boundary", string(specimen.failure) + " error boundary"} {
				if !strings.Contains(ansi.Strip(legend), label) {
					t.Errorf("legend missing %q: %q", label, ansi.Strip(legend))
				}
			}
		})
	}
}
