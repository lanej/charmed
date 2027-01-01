package theme

import "image/color"

// TabColors identifies the active and inactive tab independently of keyboard focus.
type TabColors struct {
	ActiveForeground, ActiveBackground     color.Color
	InactiveForeground, InactiveBackground color.Color
}

func darkTabs(p PaletteConfig) TabColors {
	return TabColors{
		ActiveForeground: p.role(roleTabActiveFg), ActiveBackground: p.role(roleTabActiveBg),
		InactiveForeground: p.role(roleTabInactiveFg), InactiveBackground: p.role(roleTabInactiveBg),
	}
}
