// Package verify offers convenience routenes for content verification.
package verify

import (
	"fmt"
	"strings"
)

// Travel constains verification state.
type travel struct {
	differs      []differ
	pathExcludes []string
}

func (t *travel) pathExcluded(s string) bool {
	for _, ex := range t.pathExcludes {
		if !strings.HasPrefix(s, ex) {
			continue
		}
		if len(ex) < len(s) && s[len(ex)] != '/' && s[len(ex)] != '[' {
			continue
		}
		return true
	}
	return false
}

// Differ represents a verification failure.
type differ struct {
	path string // location of mismatch
	msg  string // reason
}

// Segment is a differ.path component (for lazy formatting).
type segment struct {
	format string
	arg    interface{}
}

func (t *travel) differf(path []segment, format string, args ...interface{}) {
	var b strings.Builder
	for _, seg := range path {
		fmt.Fprintf(&b, seg.format, seg.arg)
	}
	d := differ{path: b.String()}

	if t.pathExcluded(d.path) {
		return
	}

	if len(t.differs) > 99 {
		if len(t.differs) > 100 {
			return // output truncated
		}
		d.msg = "…"
	} else {
		d.msg = fmt.Sprintf(format, args...)
	}

	t.differs = append(t.differs, d)
}

func (t *travel) report(name string) string {
	if len(t.differs) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("verification for ")
	b.WriteString(name)
	b.WriteByte(':')

	for _, d := range t.differs {
		b.WriteByte('\n')

		if d.path != "" {
			b.WriteString(d.path)
			b.WriteString(": ")
		}

		lines := strings.Split(d.msg, "\n")
		b.WriteString(lines[0])
		for _, s := range lines[1:] {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat(" ", len(d.path)+2))
			b.WriteString(s)
		}
	}

	return b.String()
}
