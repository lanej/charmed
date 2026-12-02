package tui

import (
	"fmt"
	"image/color"
	"slices"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/layout"
)

// Inspection is a saved native measurement attempt. Coordinates are zero-based,
// half-open terminal cells. A blocked attempt contains a diagnostic preview, not
// an accepted frame. Inspection does not approve exceptions or infer application state.
type Inspection struct {
	Format       string                 `json:"format"`
	Viewport     InspectionViewport     `json:"viewport"`
	Variant      string                 `json:"variant"`
	Registered   []string               `json:"registered"`
	Regions      []InspectionRegion     `json:"regions"`
	Hidden       []InspectionOmission   `json:"hidden"`
	Diagnostics  []InspectionDiagnostic `json:"diagnostics"`
	Render       InspectionRender       `json:"render"`
	Capabilities InspectionCapabilities `json:"capabilities"`
	Rows         [][]InspectionRun      `json:"rows"`
	// Content is the native ANSI composition underlying Rows. It is omitted from
	// JSON because saved rows carry inert text and styles, never terminal effects.
	Content string `json:"-"`
}

type InspectionViewport struct {
	Columns int `json:"columns"`
	Rows    int `json:"rows"`
}

type InspectionSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type InspectionRegion struct {
	ID          string         `json:"id"`
	X           int            `json:"x"`
	Y           int            `json:"y"`
	Width       int            `json:"width"`
	Height      int            `json:"height"`
	ContentSize InspectionSize `json:"contentSize"`
}

type InspectionOmission struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type InspectionDiagnostic struct {
	Rule      layout.Rule `json:"rule"`
	Scope     string      `json:"scope"`
	Regions   []string    `json:"regions"`
	Message   string      `json:"message"`
	Exception string      `json:"exception"`
}

type InspectionStatus string

const (
	InspectionAccepted InspectionStatus = "accepted"
	InspectionBlocked  InspectionStatus = "blocked"
)

type InspectionRender struct {
	Status  InspectionStatus `json:"status"`
	Preview bool             `json:"preview"`
}

// InspectionCapabilities describes recorded facts, not the capabilities of the
// user's terminal. Palette/default paint remains unresolved without its context.
type InspectionCapabilities struct {
	Width      string `json:"width"`
	Foreground string `json:"foreground"`
	Background string `json:"background"`
	Attributes bool   `json:"attributes"`
	Hyperlinks string `json:"hyperlinks"`
}

// InspectionRun preserves one native grapheme, or adjacent ASCII cells with the
// same style. Runs never cross a declared region edge or combine ink with spaces.
// Link is evidence only; a report must not activate it or terminal control effects.
type InspectionRun struct {
	Text           string          `json:"text"`
	Width          int             `json:"width"`
	Foreground     string          `json:"fg,omitempty"`
	Background     string          `json:"bg,omitempty"`
	Attributes     []string        `json:"attributes,omitempty"`
	UnderlineColor string          `json:"underlineColor,omitempty"`
	Link           *InspectionLink `json:"link,omitempty"`
	Unresolved     []string        `json:"unresolved,omitempty"`
}

type InspectionLink struct {
	URL    string `json:"url"`
	Params string `json:"params"`
}

// InspectFrame measures and composes the supplied visible views using Render's
// native path, while retaining blocked diagnostics for review. It does not alter
// the plan, exceptions, or retained region cache. Calls follow Screen's serialized
// lifecycle. Arrangement and missing-view failures return an error with no capture;
// design-rule failures return a blocked inspection and a diagnostic preview.
func (s *Screen) InspectFrame(views map[string]string) (Inspection, error) {
	attempt, err := s.measureFrame(views, true)
	if err != nil {
		return Inspection{}, err
	}

	size := s.plan.Size()

	result := Inspection{
		Format: "charmed-inspection/v1", Viewport: InspectionViewport{Columns: size.Width, Rows: size.Height}, Variant: s.plan.Variant(),
		Registered: slices.Clone(s.ids), Regions: attempt.regions,
		Hidden: []InspectionOmission{}, Diagnostics: []InspectionDiagnostic{},
		Render:       InspectionRender{Status: InspectionAccepted},
		Capabilities: InspectionCapabilities{Width: "grapheme", Foreground: "rgb-or-unresolved", Background: "rgb-or-unresolved", Attributes: true, Hyperlinks: "recorded"},
	}
	for _, omission := range s.plan.Hidden() {
		result.Hidden = append(result.Hidden, InspectionOmission{ID: omission.ID, Reason: omission.Reason})
	}

	for _, diagnostic := range attempt.diagnostics {
		result.Diagnostics = append(result.Diagnostics, InspectionDiagnostic{Rule: diagnostic.Rule, Scope: diagnostic.Scope, Regions: slices.Clone(diagnostic.Regions), Message: diagnostic.Message, Exception: diagnostic.Exception})
	}

	if layout.Enforce(attempt.diagnostics) != nil {
		result.Render = InspectionRender{Status: InspectionBlocked, Preview: true}
	}

	result.Content = s.compose(attempt.layers)

	result.Rows, err = inspectionRows(result.Content, result.Regions, result.Viewport)
	if err != nil {
		return Inspection{}, err
	}

	return result, nil
}

func inspectionRows(content string, regions []InspectionRegion, viewport InspectionViewport) ([][]InspectionRun, error) {
	lines := uv.NewStyledString(content).Lines(ansi.GraphemeWidth)
	if len(lines) != viewport.Rows {
		return nil, fmt.Errorf("native composition has %d rows, expected %d", len(lines), viewport.Rows)
	}

	rows := make([][]InspectionRun, len(lines))
	for y, line := range lines {
		edges := map[int]bool{}

		for _, region := range regions {
			if y >= region.Y && y < region.Y+region.Height {
				edges[region.X], edges[region.X+region.Width] = true, true
			}
		}

		x := 0

		var previous uv.Cell

		for _, cell := range line {
			if cell.Width <= 0 || cell.Content == "" {
				return nil, fmt.Errorf("unresolved native cell at (%d,%d)", x, y)
			}

			ascii := len(cell.Content) == 1 && cell.Content[0] >= ' ' && cell.Content[0] <= '~'
			if n := len(rows[y]); n > 0 && ascii && !edges[x] && previous.Style.Equal(&cell.Style) && previous.Link == cell.Link {
				last := &rows[y][n-1]
				if last.Width == len(last.Text) && (last.Text[0] == ' ') == (cell.Content == " ") {
					last.Text += cell.Content
					last.Width += cell.Width
					x += cell.Width

					continue
				}
			}

			rows[y] = append(rows[y], inspectCell(cell))
			previous = cell
			x += cell.Width
		}

		if x != viewport.Columns {
			return nil, fmt.Errorf("native row %d has %d columns, expected %d", y, x, viewport.Columns)
		}
	}

	return rows, nil
}

func inspectCell(cell uv.Cell) InspectionRun {
	run := InspectionRun{Text: cell.Content, Width: cell.Width}
	run.Foreground = inspectionColor(cell.Style.Fg, "foreground", &run.Unresolved)

	run.Background = inspectionColor(cell.Style.Bg, "background", &run.Unresolved)
	if cell.Style.UnderlineColor != nil {
		run.UnderlineColor = inspectionColor(cell.Style.UnderlineColor, "underline", &run.Unresolved)
	}

	attributes := []struct {
		mask uint8
		name string
	}{{uv.AttrBold, "bold"}, {uv.AttrFaint, "faint"}, {uv.AttrItalic, "italic"}, {uv.AttrBlink, "blink"}, {uv.AttrRapidBlink, "rapid-blink"}, {uv.AttrReverse, "reverse"}, {uv.AttrConceal, "conceal"}, {uv.AttrStrikethrough, "strikethrough"}}
	for _, attribute := range attributes {
		if cell.Style.Attrs&attribute.mask != 0 {
			run.Attributes = append(run.Attributes, attribute.name)
		}
	}

	underlines := map[uv.Underline]string{uv.UnderlineNone: "", uv.UnderlineSingle: "underline", uv.UnderlineDouble: "double-underline", uv.UnderlineCurly: "curly-underline", uv.UnderlineDotted: "dotted-underline", uv.UnderlineDashed: "dashed-underline"}
	if underline, ok := underlines[cell.Style.Underline]; !ok {
		run.Unresolved = append(run.Unresolved, fmt.Sprintf("underline:%d", cell.Style.Underline))
	} else if underline != "" {
		run.Attributes = append(run.Attributes, underline)
	}

	if cell.Link.URL != "" || cell.Link.Params != "" {
		run.Link = &InspectionLink{URL: cell.Link.URL, Params: cell.Link.Params}
	}

	return run
}

func inspectionColor(value color.Color, property string, unresolved *[]string) string {
	var reason string

	switch value := value.(type) {
	case nil:
		reason = "default"
	case color.RGBA:
		if value.A == 255 {
			return fmt.Sprintf("#%02x%02x%02x", value.R, value.G, value.B)
		}

		reason = "alpha"
	case ansi.RGBColor:
		return fmt.Sprintf("#%02x%02x%02x", value.R, value.G, value.B)
	case ansi.BasicColor:
		reason = fmt.Sprintf("ansi:%d", value)
	case ansi.IndexedColor:
		reason = fmt.Sprintf("ansi256:%d", value)
	default:
		reason = fmt.Sprintf("unsupported:%T", value)
	}

	*unresolved = append(*unresolved, property+":"+reason)

	return ""
}
