# docrot

docrot checks Go doc comments for incorrect opening names, broken symbol
and web links, unbracketed references, and unused link definitions.

## Install

```sh
go install ./cmd/docrot
```

## Usage

From the Go module you want to check, run:

```sh
docrot ./...
```

### golangci-lint

docrot is a [module plugin][module-plugins], so golangci-lint needs a custom
build. Describe the build in `.custom-gcl.yml`:

```yaml
version: v2.15.0
plugins:
  - module: github.com/nieomylnieja/docrot
    import: github.com/nieomylnieja/docrot/plugin
    version: v0.3.0
```

Enable the linter in `.golangci.yml`. Both settings are optional and default to
`false`:

```yaml
version: "2"
linters:
  enable:
    - docrot
  settings:
    custom:
      docrot:
        type: module
        description: Checks Go doc comments.
        settings:
          no-check-urls: true
          no-check-references: true
```

Build and run it:

```sh
golangci-lint custom
./custom-gcl run
```

golangci-lint caches results, so a link that breaks later is not reported until
the package changes or you run `./custom-gcl cache clean`.

### Go API

Package `github.com/nieomylnieja/docrot/linter` exports the
[analyzer][go-analysis] for use in other tools:

```go
analyzer := linter.New()
```

[module-plugins]: https://golangci-lint.run/docs/plugins/module-plugins/
[go-analysis]: https://pkg.go.dev/golang.org/x/tools/go/analysis

## Rules

| Rule | Reports | Disable with |
| --- | --- | --- |
| [`comment-name`](#comment-name) | Comments that do not start with the declared name | |
| [`symbol-link`](#symbol-link) | Bracketed links to symbols that do not exist | |
| [`symbol-reference`](#symbol-reference) | Known symbols mentioned without brackets | `no-check-references` |
| [`unused-link`](#unused-link) | Link definitions that the comment never uses | |
| [`web-link`](#web-link) | URLs that return HTTP 404 or 410 | `no-check-urls` |

Pass the names in the last column as command flags, such as `-no-check-urls`,
or as golangci-lint settings. Rules without one are always active.

Code blocks in doc comments are skipped.

### comment-name

Comments for single exported declarations must start with the declared name:

```diff
-// Start runs the worker.
+// Run runs the worker.
 func Run() {}
```

Articles (`A`, `An`, `The`) are allowed before the name. Missing comments are
allowed. Go test functions in `_test.go` files are exempt from this rule.

### symbol-link

Bracketed symbol links must resolve, including unexported symbols:

```diff
-// Read uses [io.Missing].
+// Read uses [io.Reader].
 func Read() {}
```

#### Unimported packages

Imports are optional for links. Use a standard package name (`[os.Open]`) or
a full import path (`[net/http.Client.Do]`). Resolution uses the current Go
environment and cached dependencies without downloads or module changes.
Unavailable packages produce a separate validation diagnostic.

### symbol-reference

References to known symbols need brackets:

```diff
-// Run calls Stop.
+// Run calls [Stop].
 func Run() {}

 func Stop() {}
```

The check covers names with uppercase letters and qualified names, including
field and interface method docs. Opening declaration names, bare lowercase
words, and unknown names are ignored. Ordinary words that match symbols can
trigger warnings.

Disable these warnings with `docrot -no-check-references ./...`.
Bracketed links are still checked.

### unused-link

Use a label in the same doc comment or remove its definition:

```diff
-// Run executes the operation.
+// Run executes the operation. See [Guide].
 //
 // [Guide]: https://example.com/guide
 func Run() {}
```

References in code blocks do not count as uses. This check stays active with
`-no-check-urls` or `-no-check-references`.

### web-link

HTTP and HTTPS URLs are checked by default. If this URL returns HTTP 404 or 410,
docrot reports it:

```go
// Help links to https://example.com/removed.
func Help() {}
```

The check follows redirects and covers bare URLs and used link definitions.
Other HTTP responses and network failures are inconclusive.

Run URL checks on source you trust. Skip HTTP requests with
`docrot -no-check-urls ./...`.
