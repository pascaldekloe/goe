package verify

import (
	"strings"
	"testing"
)

func TestReportLimit(t *testing.T) {
	var tr travel
	for i := 0; i < 1000; i++ {
		tr.differf(nil, "some difference")
	}
	got := tr.report("test")

	const wantStart = `verification for test:
some difference
some difference
`
	if !strings.HasPrefix(got, wantStart) {
		t.Errorf("want start %q, got %q",
			wantStart, got[:min(len(got), len(wantStart))])
	}

	const wantEnd = `
some difference
…`
	if !strings.HasSuffix(got, wantEnd) {
		t.Errorf("want end %q, got %q",
			wantEnd, got[max(0, len(got)-len(wantEnd)):])
	}
}
