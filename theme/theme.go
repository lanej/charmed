// Package theme defines the semantic colors and terminal policies shared by components.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type Mode string

const (
	Dark     Mode = "dark"
	Light    Mode = "light"
	Contrast Mode = "contrast"
	Mono     Mode = "mono"
)

// MarkupColors separates document structure and references from UI and status colors.
// Zero values inherit the renderer's legacy theme roles.
type MarkupColors struct{ Heading, Link, LinkDestination, Strong, Code, List, Quote, TableHeader color.Color }

// Theme is a value: a preview can change its theme without mutating other sessions.
type Theme struct {
	passiveFrame                                                 passiveFrameColors
	Mode                                                         Mode
	ASCII                                                        bool
	ReducedMotion                                                bool
	Background, Surface, Foreground, Muted, Border, Accent       color.Color
	GuideColor                                                   color.Color
	PassiveBorderColor                                           color.Color
	FocusBorder, SelectionForeground, SelectionBackground        color.Color
	Link, DimLink                                                color.Color
	HeadingColor, KeyHintColor, FocusBackground, FocusForeground color.Color
	Match                                                        color.Color
	Connected, DimConnected, Disconnected, DimDisconnected       color.Color
	Disabled, DimDisabled, Fresh, DimFresh, Missing, DimMissing  color.Color
	UnknownOutcome, DimUnknownOutcome                            color.Color
	ConfigOn, ConfigOff, Canceled, DimCanceled                   color.Color
	Stale                                                        color.Color
	FatalBold                                                    bool
	Tabs                                                         TabColors
	Git                                                          GitColors
	Lexical                                                      LexicalColors
	Success, Info, Warning, Danger                               color.Color
	Unknown, Inactive, DimUnknown, DimInactive                   color.Color
	Pending, Running, Paused, DimPending, DimRunning, DimPaused  color.Color
	DimForeground, DimSuccess, DimInfo, DimWarning, DimDanger    color.Color
	Trace, Debug, Fatal, DimTrace, DimDebug, DimFatal            color.Color
	Series, Sequential                                           []color.Color
	Permissions                                                  PermissionColors
	HTTP                                                         HTTPColors
	Syntax                                                       SyntaxColors
	Markup                                                       MarkupColors
	Diff                                                         DiffColors
}

func New(mode Mode) Theme {
	t := Theme{Mode: mode}
	switch mode {
	case Light:
		t.Background, t.Foreground = hex("#f8fafc"), hex("#172033")
		t.Surface = hex("#edf2f7")
		t.Muted, t.Border, t.Accent = hex("#526176"), hex("#94a3b8"), hex("#075985")
		t.Success, t.Warning, t.Danger = hex("#166534"), hex("#92400e"), hex("#b91c1c")
		t.Info = hex("#1d4ed8")
		t.DimLink = hex("#3d6672")
		t.Trace, t.Debug, t.Fatal = hex("#626262"), hex("#0e667b"), hex("#a21caf")
		t.DimTrace, t.DimDebug, t.DimFatal = hex("#666666"), hex("#477483"), hex("#96529c")
		t.SelectionBackground = hex("#d1e8e3")
		t.Unknown, t.Inactive = hex("#475e86"), hex("#626262")
		t.DimUnknown, t.DimInactive = hex("#5c6e8a"), hex("#666666")
		t.Pending, t.Running, t.Paused = hex("#345a9c"), hex("#146375"), hex("#756044")
		t.DimPending, t.DimRunning, t.DimPaused = hex("#526fa0"), hex("#426f7c"), hex("#7f6b51")
		t.DimForeground, t.DimSuccess, t.DimInfo, t.DimWarning, t.DimDanger = hex("#526176"), hex("#477451"), hex("#526fa8"), hex("#8a6841"), hex("#a05b5b")
		t.Series = colors("#6654ad", "#3568b0", "#a3497f", "#8c663d", "#575ba6")
		t.Sequential = colors("#e5ecf7", "#b6cbea", "#80a4d3", "#4e79b0", "#1d3e6e")
	case Contrast:
		t.Background, t.Foreground = hex("#000000"), hex("#ffffff")
		t.Surface = hex("#151515")
		t.Muted, t.Border, t.Accent = hex("#d0d0d0"), hex("#ffffff"), hex("#67e8f9")
		t.Success, t.Warning, t.Danger = hex("#86efac"), hex("#fde047"), hex("#fca5a5")
		t.Info = hex("#93c5fd")
		t.DimLink = hex("#65bac7")
		t.Trace, t.Debug, t.Fatal = hex("#b0b0b0"), hex("#67e8f9"), hex("#f0abfc")
		t.DimTrace, t.DimDebug, t.DimFatal = hex("#929292"), hex("#69b5c0"), hex("#c387ce")
		t.SelectionBackground = hex("#1c4245")
		t.Unknown, t.Inactive = hex("#b7c9ed"), hex("#b0b0b0")
		t.DimUnknown, t.DimInactive = hex("#8da4cb"), hex("#929292")
		t.Pending, t.Running, t.Paused = hex("#abc1ff"), hex("#88ddeb"), hex("#e1ccb1")
		t.DimPending, t.DimRunning, t.DimPaused = hex("#8ba2da"), hex("#65aab7"), hex("#b5a28a")
		t.DimForeground, t.DimSuccess, t.DimInfo, t.DimWarning, t.DimDanger = hex("#c0c0c0"), hex("#6cbe80"), hex("#739ac7"), hex("#c5b75a"), hex("#d48282")
		t.Series = colors("#c8b4ff", "#9ac2ff", "#f4b0d8", "#e8c49a", "#abb6ff")
		t.Sequential = colors("#18283f", "#354f76", "#5b81b0", "#8db5e1", "#d9ebff")
	case Mono:
		t.ASCII, t.ReducedMotion = true, true
		t.Background, t.Surface = hex("#000000"), hex("#151515")
		t.Foreground, t.Muted, t.Border, t.Accent = hex("#ffffff"), hex("#bdbdbd"), hex("#777777"), hex("#ffffff")
		t.DimLink = t.Muted
		t.Sequential = colors("#202020", "#505050", "#808080", "#b0b0b0", "#eeeeee")
	default:
		return darkPalette(PaletteConfig{})
	}

	t.FocusBorder, t.SelectionForeground = t.Accent, t.Foreground
	t.Link = t.Accent
	t.Permissions = permissionColors(t.Mode, PaletteConfig{})
	t.HTTP, t.Syntax = httpColors(t.Mode, PaletteConfig{})
	t.Diff = diffColors(t.Mode, PaletteConfig{})

	return t
}

func hex(s string) color.Color { return lipgloss.Color(s) }

func colors(values ...string) []color.Color {
	result := make([]color.Color, len(values))
	for i, value := range values {
		result[i] = hex(value)
	}

	return result
}

// InlinePadding is the horizontal inset shared by controls and panel content, in cells.
const InlinePadding = SpaceSmall

func (t Theme) Text() lipgloss.Style   { return lipgloss.NewStyle().Foreground(t.Foreground) }
func (t Theme) Subtle() lipgloss.Style { return lipgloss.NewStyle().Foreground(t.Muted) }

// GuideStyle styles optional tree connectors, including rails and branch endings.
// Labels and state indicators retain their own styles. An unset GuideColor inherits Muted.
func (t Theme) GuideStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(fallbackColor(t.GuideColor, t.Muted))
}

func (t Theme) Heading() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(fallbackColor(t.HeadingColor, t.Accent)).Bold(true)
}

// KeyHintStyle styles the key binding independently of its description.
func (t Theme) KeyHintStyle() lipgloss.Style {
	style := t.Heading()
	if t.KeyHintColor != nil {
		style = style.Foreground(t.KeyHintColor)
	}

	return style
}

func fallbackColor(value, fallback color.Color) color.Color {
	if value == nil {
		return fallback
	}

	return value
}

func sameColor(left, right color.Color) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}

	return color.RGBA64Model.Convert(left) == color.RGBA64Model.Convert(right)
}

// Control reserves the same inset as Focus so selection does not move its label.
func (t Theme) Control() lipgloss.Style { return t.Text().Padding(0, InlinePadding) }

func (t Theme) Focus() lipgloss.Style {
	if t.Mode == Mono {
		return t.Control().Bold(true).Reverse(true)
	}

	return t.Control().Foreground(fallbackColor(t.FocusForeground, t.Background)).Background(fallbackColor(t.FocusBackground, t.Accent)).Bold(true)
}

// Selection styles a padded selection surface. Nested foreground styles retain
// their colors, including native table cells and semantic pills.
func (t Theme) Selection() lipgloss.Style {
	if t.Mode == Mono {
		return t.Focus()
	}

	if t.SelectionBackground == nil {
		// WHY: Custom themes need a visible cue without assuming a fill contrast.
		return t.Control().Bold(true).Underline(true)
	}

	style := t.Control().Background(t.SelectionBackground).Bold(true)
	if t.SelectionForeground != nil {
		style = style.Foreground(t.SelectionForeground)
	}

	return style
}
func (t Theme) IsDark() bool { return t.Mode != Light }

func (t Theme) SeriesColor(index int) color.Color {
	if len(t.Series) == 0 {
		return nil
	}

	return t.Series[index%len(t.Series)]
}

// SeriesStyle keeps plotted data independent of interaction emphasis.
func (t Theme) SeriesStyle(index int) lipgloss.Style {
	style := t.Text()
	if color := t.SeriesColor(index); color != nil {
		style = style.Foreground(color)
	}

	return style
}
