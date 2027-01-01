package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCaptureUsesConfiguredPalette(t *testing.T) {
	t.Setenv("NO_COLOR", "")

	path := filepath.Join(t.TempDir(), "palette.json")
	if err := os.WriteFile(path, []byte(`{"roles":{"focus":"#123456"}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	capture := func(extra ...string) (string, error) {
		var out bytes.Buffer

		cmd := command()
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"capture", "foundations/focus"}, extra...))

		err := cmd.ExecuteContext(t.Context())

		return out.String(), err
	}

	original, err := capture()
	if err != nil {
		t.Fatal(err)
	}

	configured, err := capture("--palette", path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(configured, "48;2;18;52;86") || strings.Contains(original, "48;2;18;52;86") {
		t.Fatal("capture did not apply the configured focus background")
	}

	if ansi.Strip(original) != ansi.Strip(configured) {
		t.Fatal("changing a color changed the frame's text")
	}

	if writeErr := os.WriteFile(path, []byte(`{"roles":{"focus":"not a color"}}`), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}

	output, err := capture("--palette", path)
	if err == nil || !strings.Contains(err.Error(), "roles.focus must be #RRGGBB") || output != "" {
		t.Fatalf("invalid palette emitted %q with error %v", output, err)
	}
}
