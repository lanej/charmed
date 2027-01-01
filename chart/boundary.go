package chart

import (
	"github.com/lanej/charmed/attention"
	"github.com/lanej/charmed/feedback"
	"github.com/lanej/charmed/theme"
)

// AttentionBoundary marks a caller-supplied warning or error threshold with a
// semantic vertical bar. Monochrome retains distinct W/E markers; ASCII color
// uses a pipe. Other levels receive a neutral question mark.
func AttentionBoundary(value float64, level attention.Level, label string, t theme.Theme) BandMarker {
	glyph := '?'

	if level == attention.Warn {
		glyph = 'W'
	} else if level == attention.Error {
		glyph = 'E'
	}

	if glyph != '?' && t.Mode != theme.Mono {
		glyph = '│'

		if t.ASCII {
			glyph = '|'
		}
	}

	return BandMarker{Value: value, Glyph: glyph, Label: label, Style: feedback.AttentionStyle(level, t)}
}
