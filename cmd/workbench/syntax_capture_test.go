package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSyntaxCaptureRejectsInvalidRequests(t *testing.T) {
	invalid := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(invalid, []byte{0xff}, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, example := range []struct {
		args []string
		want string
	}{
		{nil, "requires --source and --language"},
		{[]string{"--source", invalid, "--language", "json", "--surface", "browser"}, "unknown syntax surface"},
		{[]string{"--source", invalid, "--language", "json", "--width", "7"}, "width must be between"},
		{[]string{"--source", invalid, "--language", "not-a-lexer"}, "native syntax lexer unavailable"},
		{[]string{"--source", invalid, "--language", "json"}, "must be valid UTF-8"},
	} {
		var output bytes.Buffer

		cmd := syntaxCaptureCommand()
		cmd.SetOut(&output)
		cmd.SetErr(&output)
		cmd.SetArgs(example.args)

		if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), example.want) {
			t.Errorf("%v: error %v, want %q", example.args, err, example.want)
		}

		if strings.Contains(output.String(), `"schema":`) {
			t.Errorf("invalid request emitted capture JSON: %s", output.String())
		}
	}
}

func TestSyntaxCaptureIdentifiesProductionSurfaces(t *testing.T) {
	source := []byte(`{"ready":true}`)
	build := captureTestBuild()

	for _, surface := range []string{"syntax", "codeblock"} {
		request := syntaxCaptureRequest{Language: "json", Surface: surface, Width: 80}

		capture, err := captureSyntax(request, source, build)
		if err != nil {
			t.Fatal(err)
		}

		output := strings.Join(capture.ANSIRows, "\n")
		if !strings.Contains(ansi.Strip(output), string(source)) || !strings.Contains(output, "38;2;149;181;211") {
			t.Errorf("%s did not render source with native Sage boolean blue: %q", surface, output)
		}

		if capture.Theme.Name != "sage" || len(capture.Theme.SHA256) != 64 || capture.Theme.Bytes == 0 || !strings.HasPrefix(capture.Theme.Source, "https://github.com/lanej/sage-midnight/tree/v") || !strings.HasSuffix(capture.Theme.Source, "/design-system") {
			t.Errorf("%s missing bundled theme provenance: %+v", surface, capture.Theme)
		}

		if capture.Native.Chroma != "2.27.0" || !capture.Charmed.Dirty || capture.Charmed.Revision != strings.Repeat("a", 40) {
			t.Errorf("%s lost build identity: %+v %+v", surface, capture.Native, capture.Charmed)
		}

		if surface == "syntax" {
			if capture.Native.Engine != "charmed-json" || capture.Native.Version != strings.Repeat("a", 40)+"-dirty" {
				t.Errorf("JSON scanner mislabeled as Chroma: %+v", capture.Native)
			}
		} else if capture.Native.Engine != "chroma" || capture.Native.Version != "2.27.0" || !strings.Contains(output, "48;2;23;35;30") {
			t.Errorf("code block lost Chroma identity or raised surface: %+v %q", capture.Native, output)
		}
	}

	_, err := captureSyntax(syntaxCaptureRequest{Language: "json", Surface: "syntax", Width: 8}, source, build)
	if err == nil || !strings.Contains(err.Error(), "exceeds width") {
		t.Errorf("oversized source row did not fail: %v", err)
	}
}

func TestSyntaxCaptureRequiresBuildProvenance(t *testing.T) {
	for _, mutate := range []func(*debug.BuildInfo){
		func(build *debug.BuildInfo) { build.Settings = nil },
		func(build *debug.BuildInfo) { build.Settings[1].Value = "unknown" },
		func(build *debug.BuildInfo) { build.Deps = nil },
		func(build *debug.BuildInfo) { build.Deps[0].Replace = &debug.Module{Path: "local-chroma"} },
	} {
		build := captureTestBuild()
		mutate(build)

		if _, _, err := syntaxBuild(build); err == nil {
			t.Error("incomplete or replaced native build accepted as versioned evidence")
		}
	}
}

func captureTestBuild() *debug.BuildInfo {
	return &debug.BuildInfo{
		Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: strings.Repeat("a", 40)}, {Key: "vcs.modified", Value: "true"}},
		Deps:     []*debug.Module{{Path: "github.com/alecthomas/chroma/v2", Version: "v2.27.0"}},
	}
}
