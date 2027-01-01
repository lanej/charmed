package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type passiveFrameColors struct{ base, ink color.Color }

// Spacing is measured in terminal cells, not pixels. Horizontal and vertical
// application remain explicit because character cells are taller than wide.
const (
	SpaceNone   = 0
	SpaceSmall  = 1
	SpaceMedium = 2
	SpaceLarge  = 4

	// BorderCells is the thickness of each side of a frame.
	BorderCells = 1
)

// FrameBorder exposes the native border shape with an explicit ASCII fallback.
func (t Theme) FrameBorder() lipgloss.Border {
	if t.ASCII {
		return lipgloss.ASCIIBorder()
	}

	return lipgloss.NormalBorder()
}

// BorderStyle distinguishes passive frames from focus without changing allocation.
// PassiveBorderColor wins when set. A preset's passive ink follows its original
// Border; replacing Border also replaces the implicit passive ink.
func (t Theme) BorderStyle(focused bool) lipgloss.Style {
	foreground := t.PassiveBorderColor
	if foreground == nil {
		foreground = t.Border
		if t.passiveFrame.ink != nil && sameColor(t.Border, t.passiveFrame.base) {
			foreground = t.passiveFrame.ink
		}
	}

	style := lipgloss.NewStyle().Foreground(foreground)
	if !focused {
		return style
	}

	color := t.FocusBorder
	if color == nil {
		color = t.Accent
	}

	return style.Foreground(color).Bold(true)
}

// LinkStyle keeps links recognizable independently of color. Partial custom
// themes fall back to Accent, then their ordinary text foreground.
func (t Theme) LinkStyle() lipgloss.Style {
	foreground := t.Link
	if foreground == nil {
		foreground = t.Accent
	}

	style := t.Text().Underline(true)
	if foreground != nil {
		style = style.Foreground(foreground)
	}

	return style
}
