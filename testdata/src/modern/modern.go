// The comment before the package clause is a part of this test.

package modern

import (
	"net/url"
	"path"
)

var items = []any{"a"}

type user struct{ path string }

type joiner interface {
	join(path string) string
}

type joinFunc func(path string) string

func generic[user any](v user) { // want "conflict identifier name of 'user' by testdata/src/modern/modern.go:12:6."
}

func result(u *url.URL) (path string) { // want "conflict identifier name of 'path' by testdata/src/modern/modern.go:7:2."
	return u.Path
}

func statements() {
	url := "http://example.com" // want "conflict identifier name of 'url' by testdata/src/modern/modern.go:6:2."
	_ = url
	for _, v := range items { // only uses items
		_ = v
	}
	for _, path := range items { // want "conflict identifier name of 'path' by testdata/src/modern/modern.go:7:2."
		_ = path
	}
	switch path := items[0].(type) { // want "conflict identifier name of 'path' by testdata/src/modern/modern.go:7:2."
	case string:
		_ = path
	}
	_ = func(user int) {} // want "conflict identifier name of 'user' by testdata/src/modern/modern.go:12:6."
path:
	for {
		break path
	}
	_ = user{path: path.Join("a", "b")}
}
