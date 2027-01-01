package theme

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// PaletteConfig supplies semantic colors for the dark theme. Empty fields
// inherit the bundled preset. Map values and scales use #RRGGBB strings.
type PaletteConfig struct {
	Roles      map[string]string `json:"roles"`
	Swatches   map[string]string `json:"palette"`
	Series     []string          `json:"series"`
	Sequential []string          `json:"sequential"`
}

// NewDark builds a theme from caller-supplied colors and the bundled defaults.
// The result owns its scales and remains independent of later configuration edits.
func NewDark(config PaletteConfig) (Theme, error) {
	if err := config.validate(); err != nil {
		return Theme{}, err
	}

	return darkPalette(config), nil
}

func (p PaletteConfig) validate() error {
	for group, entries := range map[string]map[string]string{"roles": p.Roles, "palette": p.Swatches} {
		for name, value := range entries {
			if !validRGB(value) {
				return fmt.Errorf("palette %s.%s must be #RRGGBB, got %q", group, name, value)
			}
		}
	}

	for group, values := range map[string][]string{"series": p.Series, "sequential": p.Sequential} {
		for index, value := range values {
			if !validRGB(value) {
				return fmt.Errorf("palette %s[%d] must be #RRGGBB, got %q", group, index, value)
			}
		}
	}

	return nil
}

func validRGB(value string) bool {
	if len(value) != 7 || value[0] != '#' {
		return false
	}

	_, err := strconv.ParseUint(value[1:], 16, 24)

	return err == nil
}

func (p PaletteConfig) roleValue(name string) string {
	if value, ok := p.Roles[name]; ok {
		return value
	}

	return defaultDarkPalette.Roles[name]
}

func (p PaletteConfig) role(name string) color.Color { return hex(p.roleValue(name)) }

func (p PaletteConfig) swatchValue(name string) string {
	if value, ok := p.Swatches[name]; ok {
		return value
	}

	return defaultDarkPalette.Swatches[name]
}

func (p PaletteConfig) swatch(name string) color.Color { return hex(p.swatchValue(name)) }

// Preserve inherited fields when an override is absent or equals the effective parent.
func (p PaletteConfig) override(role, inherited string) color.Color {
	value, supplied := p.Roles[role]
	if !supplied {
		value = defaultDarkPalette.Roles[role]
		if value == defaultDarkPalette.Roles[inherited] {
			return nil
		}
	}

	if strings.EqualFold(value, p.roleValue(inherited)) {
		return nil
	}

	return hex(value)
}

func paletteScale(configured []string, defaults ...string) []color.Color {
	if len(configured) > 0 {
		return colors(configured...)
	}

	return colors(defaults...)
}
