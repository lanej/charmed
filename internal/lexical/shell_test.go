package lexical

import (
	"slices"
	"testing"
)

func TestShellSpanOrderRejectsAmbiguousOffsets(t *testing.T) {
	first, last := shellSpan{start: 0, end: 2}, shellSpan{start: 4, end: 5}
	if got := orderedShellSpans([]shellSpan{last, first}, 5); !slices.Equal(got, []shellSpan{first, last}) {
		t.Fatalf("disjoint byte ranges not ordered: %v", got)
	}

	for _, other := range []shellSpan{first, {start: 1, end: 4}, {start: 2, end: 2}, {start: -1, end: 0}, {start: 3, end: 6}} {
		if got := orderedShellSpans([]shellSpan{first, other}, 5); got != nil {
			t.Errorf("invalid overlay %v accepted: %v", other, got)
		}
	}
}
