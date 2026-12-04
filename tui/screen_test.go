package tui_test

import (
	"errors"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lanej/charmed/layout"
	"github.com/lanej/charmed/theme"
	"github.com/lanej/charmed/tui"
)

func TestNativeInspectionPreservesBlockedAttemptAndCellEvidence(t *testing.T) {
	s := screen(t, "label", "value")

	root := &layout.Flex{Children: []layout.Slot{
		{Node: &layout.Region{ID: "label"}, Track: layout.Fixed(3)},
		{Node: &layout.Region{ID: "value"}, Track: layout.Grow(1)},
	}}
	if err := s.Arrange(root, layout.Size{Width: 12, Height: 1}); err != nil {
		t.Fatal(err)
	}

	views := map[string]string{"label": "long", "value": "\x1b[1;38;2;241;140;150m界e\u0301\x1b[0m"}

	captured, err := s.InspectFrame(views)
	if err != nil {
		t.Fatal(err)
	}

	if captured.Render.Status != tui.InspectionBlocked || !captured.Render.Preview {
		t.Fatalf("rejected native render must remain a diagnostic preview: %+v", captured.Render)
	}

	if len(captured.Diagnostics) != 1 || captured.Diagnostics[0].Exception != "" || captured.Diagnostics[0].Scope != "label" {
		t.Fatalf("original unexcepted diagnostic was lost: %+v", captured.Diagnostics)
	}

	if captured.Regions[0].ContentSize.Width != 4 || captured.Regions[0].Width != 3 {
		t.Fatalf("expected original width 4 into 3, got %+v", captured.Regions[0])
	}

	x, found := 0, false

	for _, run := range captured.Rows[0] {
		if run.Text == "界" {
			if x != 3 || run.Width != 2 || run.Foreground != "#f18c96" || !slices.Contains(run.Attributes, "bold") {
				t.Fatalf("native grapheme/style evidence changed at x=%d: %+v", x, run)
			}

			found = true
		}

		x += run.Width
	}

	if !found || x != 12 {
		t.Fatalf("native rows lost graphemes or terminal width: found=%v columns=%d", found, x)
	}

	_, err = s.Render(views)

	var rejected *layout.RuleError
	if !errors.As(err, &rejected) || len(rejected.Diagnostics) != 1 || rejected.Diagnostics[0].Exception != "" {
		t.Fatalf("inspection changed strict rendering policy: %v", err)
	}

	views["label"] = "ok"

	accepted, err := s.InspectFrame(views)
	if err != nil {
		t.Fatal(err)
	}

	frame, err := s.Render(views)
	if err != nil {
		t.Fatal(err)
	}

	if accepted.Render.Status != tui.InspectionAccepted || accepted.Render.Preview || accepted.Content != frame.Content {
		t.Fatal("accepted inspection diverged from the native frame")
	}
}

func responsive() layout.Node {
	return &layout.Responsive{Name: "workspace", Variants: []layout.Variant{
		{Name: "wide", Min: layout.Size{Width: 80, Height: 16}, Root: &layout.SplitPane{First: &layout.Region{ID: "main", Min: layout.Size{Width: 30, Height: 2}}, Second: &layout.Region{ID: "details", Min: layout.Size{Width: 30, Height: 2}}, Gap: 1}},
		{Name: "focused", Root: &layout.Region{ID: "main", Min: layout.Size{Width: 10, Height: 2}, Exceptions: []layout.Exception{{Rule: layout.SingleRegion, Reason: "Narrow focus view; details are available through the parent focus switch."}}}, Hidden: []layout.Omission{{ID: "details", Reason: "Focused view selected by terminal size."}}},
	}}
}

func screen(t *testing.T, ids ...string) *tui.Screen {
	t.Helper()

	s, err := tui.NewScreen(ids...)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestScreenCoverageResizeAndValidation(t *testing.T) {
	s := screen(t, "main", "details")

	cases, err := s.CheckLayouts(responsive(), layout.Size{Width: 120, Height: 30}, layout.Size{Width: 40, Height: 12})
	if err != nil || len(cases) != 2 {
		t.Fatalf("validation: %v", err)
	}

	if _, err := s.CheckLayouts(responsive(), layout.Size{Width: 120, Height: 30}); err == nil {
		t.Fatal("unexercised responsive variant accepted")
	}

	if err := s.Arrange(responsive(), layout.Size{Width: 120, Height: 30}); err != nil {
		t.Fatal(err)
	}

	if bounds, ok := s.Region("details"); !ok || bounds != image.Rect(60, 0, 120, 30) {
		t.Fatalf("unexpected bounds: %v", bounds)
	}

	if err := s.Arrange(responsive(), layout.Size{Width: 40, Height: 12}); err != nil {
		t.Fatal(err)
	}

	if _, ok := s.Region("details"); ok {
		t.Fatal("hidden region has an allocation")
	}

	if !strings.Contains(s.Inspect(), "Focused view selected") {
		t.Fatal("hidden reason is not inspectable")
	}

	capture, captureErr := s.InspectFrame(map[string]string{"main": "\x1b[31mred\x1b[0m"})
	if captureErr != nil {
		t.Fatal(captureErr)
	}

	if len(capture.Registered) != 2 || len(capture.Hidden) != 1 || capture.Hidden[0].ID != "details" || capture.Hidden[0].Reason != "Focused view selected by terminal size." {
		t.Fatalf("inspection lost declared coverage: %+v", capture)
	}

	if first := capture.Rows[0][0]; first.Foreground != "" || !slices.Contains(first.Unresolved, "foreground:ansi:1") {
		t.Fatalf("terminal palette color became resolved RGB: %+v", first)
	}

	if len(capture.Diagnostics) != 1 || capture.Diagnostics[0].Exception == "" || capture.Render.Status != tui.InspectionAccepted {
		t.Fatalf("accepted native exception lost its provenance: %+v", capture.Diagnostics)
	}

	if err := s.Arrange(&layout.Region{ID: "main"}, layout.Size{Width: 40, Height: 12}); err == nil {
		t.Fatal("missing region accepted")
	}

	if _, err := s.Render(map[string]string{"main": "old"}); err == nil {
		t.Fatal("failed resize kept rendering stale arrangement")
	}

	if _, ok := s.Region("main"); ok {
		t.Fatal("failed resize exposed stale bounds")
	}
}

func TestFrameRejectsMissingUnknownAndClippedViews(t *testing.T) {
	s := screen(t, "main", "details")
	if err := s.Arrange(responsive(), layout.Size{Width: 80, Height: 20}); err != nil {
		t.Fatal(err)
	}

	for _, views := range []map[string]string{{"main": "x"}, {"main": "x", "unknown": "y"}, {"main": strings.Repeat("x", 100), "details": "ok"}} {
		frame, err := s.Render(views)
		if err == nil || frame.Content != "" {
			t.Fatal("invalid render returned a frame")
		}
	}

	left := lipgloss.NewStyle().Bold(true).Render("界e\u0301")

	frame, err := s.Render(map[string]string{"main": left, "details": "inspect"})
	if err != nil {
		t.Fatal(err)
	}

	if lipgloss.Width(frame.Content) != 80 || lipgloss.Height(frame.Content) != 20 {
		t.Fatal("frame escaped its allocation")
	}

	if !strings.Contains(ansi.Strip(frame.Content), "界e\u0301") {
		t.Fatal("grapheme data was lost")
	}

	if !strings.Contains(s.RegionMap(theme.New(theme.Dark)), "details") {
		t.Fatal("region map missing identity")
	}
}

func TestClippingExceptionsRemainScopedAndInspectable(t *testing.T) {
	s := screen(t, "label", "value")

	root := &layout.Flex{Children: []layout.Slot{
		{Node: &layout.Region{ID: "label", Exceptions: []layout.Exception{{Rule: layout.ContentClipped, Reason: "The full identifier is available in the inspector."}}}, Track: layout.Fixed(5)},
		{Node: &layout.Region{ID: "value"}, Track: layout.Grow(1)},
	}}
	if err := s.Arrange(root, layout.Size{Width: 20, Height: 2}); err != nil {
		t.Fatal(err)
	}

	frame, err := s.Render(map[string]string{"label": "long identifier", "value": "ok"})
	if err != nil {
		t.Fatal(err)
	}

	if len(frame.Diagnostics) != 1 || frame.Diagnostics[0].Exception == "" {
		t.Fatal("clipping exception not reported")
	}

	if _, err := s.Render(map[string]string{"label": "ok", "value": strings.Repeat("x", 30)}); err == nil {
		t.Fatal("exception leaked into another region")
	}
}

func TestRenderRetainsReturnedFramesAndClearsReusedCells(t *testing.T) {
	s := screen(t, "left", "right")

	root := &layout.Flex{Children: []layout.Slot{
		{Node: &layout.Region{ID: "left"}, Track: layout.Grow(1)},
		{Node: &layout.Region{ID: "right"}, Track: layout.Grow(1)},
	}}
	if err := s.Arrange(root, layout.Size{Width: 20, Height: 4}); err != nil {
		t.Fatal(err)
	}

	first, err := s.Render(map[string]string{"left": "\x1b[44m界old\x1b[0m\nbottom", "right": "original"})
	if err != nil {
		t.Fatal(err)
	}

	retained := []byte(first.Content)

	if _, err := s.Render(map[string]string{"left": strings.Repeat("x", 50), "right": ""}); err == nil {
		t.Fatal("oversized content bypassed validation")
	}

	s.RegionMap(theme.New(theme.Dark))

	for _, size := range []layout.Size{{Width: 20, Height: 4}, {Width: 12, Height: 2}, {Width: 30, Height: 6}} {
		if err := s.Arrange(root, size); err != nil {
			t.Fatal(err)
		}

		frame, err := s.Render(map[string]string{"left": "z", "right": ""})
		if err != nil {
			t.Fatal(err)
		}

		if frame.Content != layout.Fit("z", size) {
			t.Fatalf("old cells, colors or region-map borders survived at %v: %q", size, frame.Content)
		}
	}

	if first.Content != string(retained) {
		t.Fatal("subsequent rendering mutated an already-returned frame")
	}
}

func TestCopiedScreensRenderIndependently(t *testing.T) {
	original := screen(t, "left", "right")
	root := &layout.Flex{Children: []layout.Slot{
		{Node: &layout.Region{ID: "left"}, Track: layout.Grow(1)},
		{Node: &layout.Region{ID: "right"}, Track: layout.Grow(1)},
	}}

	size := layout.Size{Width: 20, Height: 4}
	if err := original.Arrange(root, size); err != nil {
		t.Fatal(err)
	}

	if _, err := original.Render(map[string]string{"left": "warm", "right": ""}); err != nil {
		t.Fatal(err)
	}

	clone := *original

	var workers sync.WaitGroup
	for index, model := range []*tui.Screen{original, &clone} {
		workers.Go(func() {
			content := []string{"original", "clone"}[index]
			for range 20 {
				frame, err := model.Render(map[string]string{"left": content, "right": ""})
				if err != nil {
					t.Error(err)
					return
				}

				if frame.Content != layout.Fit(content, size) {
					t.Error("copied screens shared mutable rendering cells")
					return
				}
			}
		})
	}

	workers.Wait()
}
