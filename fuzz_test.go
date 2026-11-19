package rumble

import (
	"html"
	"strings"
	"testing"
)

var fuzzSeeds = []string{
	"",
	"plain",
	`<script>alert(1)</script>`,
	`"><img src=x onerror=alert(1)>`,
	`'single' & "double"`,
	"&amp; &lt; &#34;",
	"</style></script><!--",
	"<",
	"/",
	"\x00\xff",
}

func innerHTML(t *testing.T, rendered, open, close string) string {
	t.Helper()
	if !strings.HasPrefix(rendered, open) || !strings.HasSuffix(rendered, close) {
		t.Fatalf("unexpected markup: %q", rendered)
	}
	return strings.TrimSuffix(strings.TrimPrefix(rendered, open), close)
}

func FuzzTextEscaping(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		inner := innerHTML(t, P(s).String(), "<p>", "</p>")
		if strings.ContainsAny(inner, `<>"'`) {
			t.Fatalf("text %q rendered with markup characters: %q", s, inner)
		}
		if got := html.UnescapeString(inner); got != s {
			t.Fatalf("text %q rendered as %q, which reads back as %q", s, inner, got)
		}
	})
}

func FuzzAttributeEscaping(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		value := innerHTML(t, Div(Attr("title", s)).String(), `<div title="`, `"></div>`)
		if strings.ContainsAny(value, `<>"'`) {
			t.Fatalf("value %q rendered with markup characters: %q", s, value)
		}
		if got := html.UnescapeString(value); got != s {
			t.Fatalf("value %q rendered as %q, which reads back as %q", s, value, got)
		}
	})
}

func FuzzRawTextCannotCloseElement(f *testing.F) {
	for _, a := range fuzzSeeds {
		for _, b := range fuzzSeeds {
			f.Add(a, b)
		}
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		for _, tag := range []struct {
			name string
			fn   func(...any) Hypertext
		}{
			{"script", Script},
			{"style", Style},
		} {
			rendered := tag.fn(a, Fragment(b)).String()
			inner := innerHTML(t, rendered, "<"+tag.name+">", "</"+tag.name+">")
			if strings.Contains(inner, "</") {
				t.Fatalf("%s text %q + %q can close the element: %q", tag.name, a, b, inner)
			}
		}
	})
}
