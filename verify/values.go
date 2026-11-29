package verify

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Values verifies that got contains exactly the content defined by want.
// Note that NaN always results in a mismatch. Any path excludes are omitted
// for comporison.
func Values(tb testing.TB, name string, got, want interface{}, pathExcludes ...string) (ok bool) {
	t := travel{pathExcludes: pathExcludes}
	t.values(reflect.ValueOf(got), reflect.ValueOf(want), nil)

	fail := t.report(name)
	if fail != "" {
		tb.Helper()
		tb.Error(fail)
		return false
	}

	return true
}

func (t *travel) values(got, want reflect.Value, path []segment) {
	if !want.IsValid() {
		if got.IsValid() {
			t.differf(path, "Unwanted %s", got.Type())
		}
		return
	}
	if !got.IsValid() {
		t.differf(path, "Missing %s", want.Type())
		return
	}

	if got.Type() != want.Type() {
		t.differf(path, "Got type %s, want %s", got.Type(), want.Type())
		return
	}

	switch got.Kind() {

	case reflect.Struct:
		path = append(path, segment{format: "/%s"})

		var unexp []string
		for i, n := 0, got.NumField(); i < n; i++ {
			field := got.Type().Field(i)
			if field.PkgPath != "" {
				unexp = append(unexp, field.Name)
			} else {
				path[len(path)-1].arg = field.Name
				t.values(got.Field(i), want.Field(i), path)
			}
		}
		path = path[:len(path)-1]

		if len(unexp) != 0 && !reflect.DeepEqual(got.Interface(), want.Interface()) {
			t.differf(path, "Type %s with unexported fields %q not equal", got.Type(), unexp)
		}

	case reflect.Slice, reflect.Array:
		path = append(path, segment{format: "[%d]"})

		n := min(got.Len(), want.Len())
		for i := 0; i < n; i++ {
			path[len(path)-1].arg = i
			t.values(got.Index(i), want.Index(i), path)
		}
		path = path[:len(path)-1]

		if got.Len() != want.Len() {
			t.differf(path, "Got %d elements, want %d",
				got.Len(), want.Len())
			return
		}

	case reflect.Ptr:
		if got.Pointer() != want.Pointer() {
			t.values(got.Elem(), want.Elem(), path)
		}

	case reflect.Interface:
		t.values(got.Elem(), want.Elem(), path)

	case reflect.Map:
		keyFormat := "[%v]"
		if want.Type().Key().Kind() == reflect.String {
			keyFormat = "[%q]"
		}
		path = append(path, segment{format: keyFormat})

		// check presence of wanted
		for w := want.MapRange(); w.Next(); {
			path[len(path)-1].arg = w.Key().Interface()
			t.values(got.MapIndex(w.Key()), w.Value(), path)
		}

		// check absence of wanted
		for g := got.MapRange(); g.Next(); {
			wantValue := want.MapIndex(g.Key())
			if !wantValue.IsValid() {
				path[len(path)-1].arg = g.Key().Interface()
				t.values(g.Value(), wantValue, path)
			}
		}

	case reflect.Func:
		if !(got.IsNil() && want.IsNil()) {
			t.differf(path, "Can't compare functions")
		}

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if a, b := got.Int(), want.Int(); a != b {
			if a < 0xA && a > -0xA && b < 0xA && b > -0xA {
				t.differf(path, "Got %d, want %d", a, b)
			} else {
				t.differf(path, "Got %d (0x%x), want %d (0x%x)", a, a, b, b)
			}
		}

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if a, b := got.Uint(), want.Uint(); a != b {
			if a < 0xA && b < 0xA {
				t.differf(path, "Got %d, want %d", a, b)
			} else {
				t.differf(path, "Got %d (0x%x), want %d (0x%x)", a, a, b, b)
			}
		}

	case reflect.String:
		if a, b := got.String(), want.String(); a != b {
			t.differStrings(path, a, b)
		}

	default:
		if a, b := got.Interface(), want.Interface(); a != b {
			t.differf(path, "Got %v, want %v", a, b)
		}
	}
}

func (t *travel) differStrings(path []segment, got, want string) {
	if len(got) < 9 || len(want) < 9 {
		t.differf(path, "Got %q, want %q", got, want)
		return
	}

	got, want = strconv.Quote(got), strconv.Quote(want)

	// find first character which differs
	a, b := []rune(got), []rune(want)
	for i := 1; ; i++ {
		if i >= len(a) || i >= len(b) || a[i] != b[i] {
			t.differf(path, "Got %s, want %s\n    %s^",
				got, want, strings.Repeat(" ", i),
			)
			return
		}
	}
}
