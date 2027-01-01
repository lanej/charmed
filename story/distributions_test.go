package story_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/story"
	"github.com/lanej/charmed/theme"
)

func TestDistributionPreviewBoundaryKeys(t *testing.T) {
	t.Parallel()

	for _, sample := range []struct {
		profile       string
		mode          theme.Mode
		warning, fail string
	}{
		{"truecolor", theme.Dark, "│", "│"},
		{"ansi256", theme.Dark, "│", "│"},
		{"ansi16", theme.Dark, "│", "│"},
		{"none", theme.Mono, "W", "E"},
	} {
		t.Run(sample.profile, func(t *testing.T) {
			t.Parallel()

			for _, width := range []int{40, 100} {
				config := story.DefaultConfig()
				config.Columns, config.Rows = width, 16
				config.Theme, config.Profile = sample.mode, sample.profile
				config.Boundaries, config.Legend = true, true

				frame, err := story.Frame("chart/distributions", config)
				if err != nil {
					t.Fatal(err)
				}

				plain := ansi.Strip(frame)

				for _, key := range []string{sample.warning + " warning boundary", sample.fail + " error boundary"} {
					if !strings.Contains(plain, key) {
						t.Errorf("%d columns: missing boundary legend key %q in %q", width, key, plain)
					}
				}
			}
		})
	}
}
