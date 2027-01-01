package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/lanej/charmed/story"
	"github.com/lanej/charmed/theme"
)

func loadPalette(path string, config story.Config) (story.Config, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- The local operator explicitly supplies the palette file.
	if err != nil {
		return story.Config{}, err
	}

	var colors *theme.PaletteConfig
	if decodeErr := json.Unmarshal(data, &colors); decodeErr != nil {
		return story.Config{}, fmt.Errorf("decode palette %q: %w", path, decodeErr)
	}

	if colors == nil {
		return story.Config{}, fmt.Errorf("palette %q must be a JSON object", path)
	}

	resolved, err := config.WithDarkPalette(*colors)
	if err != nil {
		return story.Config{}, fmt.Errorf("palette %q: %w", path, err)
	}

	return resolved, nil
}
