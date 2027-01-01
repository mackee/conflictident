# conflictident

The linter that finds identifiers declared in a function that hide an import or a package scope identifier.

```go
import "net/url"

func f() {
	url := "https://example.com" // conflict identifier name of 'url' by main.go:3:8.
	url.Parse(url)               // and net/url is not available here
}
```

The Go compiler accepts such a declaration, and `go vet` does not report it.
Functions of the package scope are not reported.

## Usage

```console
$ go install github.com/mackee/conflictident/cmd/conflictident@latest
$ conflictident ./...
```
