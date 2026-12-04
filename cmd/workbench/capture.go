package main

import (
	"encoding/json"
	"fmt"

	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/story"
)

func captureContent(id string, config story.Config, plain, inspect bool) (string, error) {
	if inspect {
		if plain {
			return "", fmt.Errorf("--plain and --inspect select different capture formats")
		}

		captured, err := story.Inspect(id, config)
		if err != nil {
			return "", err
		}

		data, err := json.MarshalIndent(captured, "", "  ")

		return string(data), err
	}

	frame, err := story.Frame(id, config)
	if err != nil {
		return "", err
	}

	if plain {
		frame = ansi.Strip(frame)
	}

	return frame, nil
}
