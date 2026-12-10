package story

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/colorprofile"
	"github.com/lanej/charmed/tui"
)

// Inspect captures native measurements from an instrumented story's actual
// composition without running initialization commands. Currently git/browser
// supports this boundary. Unicode truecolor captures preserve source paint;
// profile conversion and ASCII projection are not measured by this exporter.
// Unsupported scenes or profiles fail instead of returning incomplete evidence.
func Inspect(id string, config Config) (result tui.Inspection, err error) {
	if validateErr := config.Validate(); validateErr != nil {
		return tui.Inspection{}, validateErr
	}

	if config.ColorProfile() != colorprofile.TrueColor || config.ASCII {
		return tui.Inspection{}, fmt.Errorf("native inspection requires Unicode truecolor; profile conversion is not captured")
	}

	definition, err := Find(id)
	if err != nil {
		return tui.Inspection{}, err
	}

	scene, err := definition.Factory(Environment{Config: config, capture: true})
	if err != nil {
		return tui.Inspection{}, err
	}

	if closer, ok := scene.(interface{ Close() error }); ok {
		defer func() { err = errors.Join(err, closer.Close()) }()
	}

	inspector, ok := scene.(interface {
		inspectFrame() (tui.Inspection, error)
	})
	if !ok {
		return tui.Inspection{}, fmt.Errorf("story %q does not export native inspection", id)
	}

	scene.Resize(config.Size())

	return inspector.inspectFrame()
}
