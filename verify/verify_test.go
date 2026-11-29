package verify

import (
	"strings"
	"testing"
)

func TestPathExcluded(t *testing.T) {
	tests := []struct {
		want         bool
		path         string
		pathExcludes []string
	}{
		{true, "/a", []string{
			"/x", "/a", "/y"}},
		{false, "/a", []string{
			"/aa", "/a/b", "/a[0]"}},

		{true, "/sub/a", []string{
			"/sub/x", "/sub/a", "/sub/y"}},
		{false, "/sub/a", []string{
			"/sub/aa", "/sub/a/b", "/a[0]"}},

		{true, "/sub/a", []string{
			"/sub"}},
		{true, "/sub[42]/a", []string{
			"/sub[42]"}},
	}

	for _, test := range tests {
		tr := travel{pathExcludes: test.pathExcludes}
		got := tr.pathExcluded(test.path)
		if got != test.want {
			t.Errorf("%q with excludes %q got %T, want %T",
				test.path, test.pathExcludes, got, test.want)
		}
	}
}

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
