package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/text"
	"github.com/lanej/charmed/theme"
	"github.com/spf13/cobra"
)

type syntaxCaptureRequest struct {
	Source   string
	Language string
	Surface  string
	Width    int
}

type captureBytes struct {
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

type captureRevision struct {
	Revision string `json:"revision"`
	Dirty    bool   `json:"dirty"`
}

type captureNative struct {
	Engine  string `json:"engine"`
	Version string `json:"version"`
	Chroma  string `json:"chroma"`
	Lexer   string `json:"lexer"`
}

type captureTheme struct {
	captureBytes
	Name   string `json:"name"`
	Source string `json:"source"`
}

type syntaxCapture struct {
	Schema   int             `json:"schema"`
	Mode     string          `json:"mode"`
	Language string          `json:"language"`
	Surface  string          `json:"surface"`
	Width    int             `json:"width"`
	Source   captureBytes    `json:"source"`
	Native   captureNative   `json:"native"`
	Charmed  captureRevision `json:"charmed"`
	Theme    captureTheme    `json:"theme"`
	ANSIRows []string        `json:"ansi_rows"`
}

func syntaxCaptureCommand() *cobra.Command {
	request := syntaxCaptureRequest{}
	cmd := &cobra.Command{
		Use:   "syntax-capture",
		Short: "Capture production syntax rendering and its build provenance as JSON",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := request.validate(); err != nil {
				return err
			}

			data, err := os.ReadFile(request.Source)
			if err != nil {
				return fmt.Errorf("read syntax source: %w", err)
			}

			if !utf8.Valid(data) {
				return errors.New("syntax source must be valid UTF-8")
			}

			build, ok := debug.ReadBuildInfo()
			if !ok {
				return errors.New("syntax capture requires Go build information")
			}

			result, err := captureSyntax(request, data, build)
			if err != nil {
				return err
			}

			return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
		},
	}
	cmd.Flags().StringVar(&request.Source, "source", "", "UTF-8 source file to render")
	cmd.Flags().StringVar(&request.Language, "language", "", "Native source language")
	cmd.Flags().StringVar(&request.Surface, "surface", "syntax", "Production surface: syntax or codeblock")
	cmd.Flags().IntVar(&request.Width, "width", 112, "Capture width in terminal cells (8–1000)")

	return cmd
}

func (request syntaxCaptureRequest) validate() error {
	if request.Source == "" || request.Language == "" {
		return errors.New("syntax capture requires --source and --language")
	}

	if request.Width < 8 || request.Width > 1000 {
		return errors.New("syntax capture width must be between 8 and 1000")
	}

	if request.Surface != "syntax" && request.Surface != "codeblock" {
		return fmt.Errorf("unknown syntax surface %q: choose syntax or codeblock", request.Surface)
	}

	if lexers.Get(request.Language) == nil {
		return fmt.Errorf("native syntax lexer unavailable for %q", request.Language)
	}

	return nil
}

func captureSyntax(request syntaxCaptureRequest, source []byte, build *debug.BuildInfo) (syntaxCapture, error) {
	result := syntaxCapture{
		Schema: 1, Mode: "native-component", Language: request.Language,
		Surface: request.Surface, Width: request.Width, Source: fingerprint(source),
	}

	var err error

	result.Charmed, result.Native, err = syntaxBuild(build)
	if err != nil {
		return result, err
	}

	palette := theme.New(theme.Dark)

	var rendered string

	if request.Surface == "codeblock" {
		rendered, err = text.CodeBlock(string(source), request.Language, request.Width, palette)
		if err != nil {
			return result, fmt.Errorf("render native code block: %w", err)
		}
	} else {
		rendered = text.Syntax(string(source), request.Language, palette)
		if request.Language == "json" {
			result.Native.Engine = "charmed-json"
			result.Native.Lexer = "charmed-json"
			result.Native.Version = result.Charmed.Revision

			if result.Charmed.Dirty {
				result.Native.Version += "-dirty"
			}
		}
	}

	result.ANSIRows = strings.Split(rendered, "\n")
	for row, line := range result.ANSIRows {
		if strings.ContainsRune(line, '\r') || ansi.StringWidth(line) > request.Width {
			return result, fmt.Errorf("native syntax row %d exceeds width %d or contains a carriage return", row+1, request.Width)
		}
	}

	bindings := theme.SageTokenSource()
	result.Theme = captureTheme{captureBytes: fingerprint([]byte(bindings)), Name: "sage"}

	for line := range strings.SplitSeq(bindings, "\n") {
		if sourceURL, ok := strings.CutPrefix(line, "// Source: "); ok {
			result.Theme.Source = sourceURL
			break
		}
	}

	if result.Theme.Source == "" {
		return result, errors.New("bundled Sage token source is missing its upstream provenance")
	}

	return result, nil
}

func syntaxBuild(build *debug.BuildInfo) (captureRevision, captureNative, error) {
	revision := captureRevision{}
	native := captureNative{Engine: "chroma", Lexer: "chroma"}
	modifiedKnown := false

	for _, setting := range build.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision.Revision = setting.Value
		case "vcs.modified":
			if setting.Value != "true" && setting.Value != "false" {
				return revision, native, errors.New("build has invalid vcs.modified information")
			}

			revision.Dirty, modifiedKnown = setting.Value == "true", true
		}
	}

	for _, dependency := range build.Deps {
		if dependency.Path == "github.com/alecthomas/chroma/v2" && dependency.Replace == nil {
			native.Version = strings.TrimPrefix(dependency.Version, "v")
			native.Chroma = native.Version
		}
	}

	if revision.Revision == "" || !modifiedKnown || native.Version == "" {
		return revision, native, errors.New("capture needs a VCS-stamped build and a versioned Chroma dependency; build with -buildvcs=true")
	}

	return revision, native, nil
}

func fingerprint(data []byte) captureBytes {
	return captureBytes{SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Bytes: len(data)}
}
