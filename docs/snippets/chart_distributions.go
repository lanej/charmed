package snippets

import (
	"github.com/lanej/charmed/attention"
	"github.com/lanej/charmed/chart"
	"github.com/lanej/charmed/theme"
)

func ExampleChartDistributions() string {
	palette := theme.New(theme.Dark)
	selected := 40.0
	comparison := chart.DistributionComparison{
		Series: []chart.DistributionSeries{
			{Label: "Reference", Mean: 20, StdDev: 3, Members: 64, HasSpread: true},
			{Label: "Candidate", Mean: 30, StdDev: 8, Members: 32, HasSpread: true, Selected: &selected},
		},
		Sigma: 3, Min: 0, Max: 60, Unit: "%", SpreadUnit: "pp",
		ShowLegend: true,
		Markers: []chart.BandMarker{
			chart.AttentionBoundary(26, attention.Warn, "warning boundary", palette),
			chart.AttentionBoundary(29, attention.Error, "error boundary", palette),
		},
	}

	return comparison.View(64, palette)
	// Markers are optional caller-supplied boundaries; no rule is inferred from spread.
}
