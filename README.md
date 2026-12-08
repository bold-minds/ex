# ex — structured, chainable errors for Go

[![tests](https://github.com/bold-minds/ex/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/bold-minds/ex/actions/workflows/test.yaml)
[![Coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/clairevnext/7e6dab674b565424f9cdb6be677b8b50/raw/coverage.json)](https://github.com/bold-minds/ex/actions/workflows/test.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bold-minds/ex.svg)](https://pkg.go.dev/github.com/bold-minds/ex)
[![License: MIT](https://img.shields.io/github/license/bold-minds/ex)](LICENSE)

An `Exception` is an error with a category, a numeric ID and an optional
inner error, and it works with `errors.Is`, `errors.As` and `errors.Unwrap`.

## Why

Handlers often need more than an error string: which kind of failure it
was (bad input, not logged in, not allowed, our fault) and a status code to
return, while keeping the original cause for logs and `errors.Is`. `ex`
carries those fields on an immutable value with no dependencies beyond the
standard library.

## Install

```bash
go get github.com/bold-minds/ex
```

Requires Go 1.24 or later (see `go.mod`).

## Quick start

```go
package main

import (
	"errors"
	"fmt"

	"github.com/bold-minds/ex"
)

var errTimeout = errors.New("connection timeout")

func loadUser(id int) error {
	return ex.New(ex.ExTypeApplicationFailure, 500, "loading user").
		WithInnerError(errTimeout)
}

func main() {
	err := loadUser(42)
	fmt.Println(err)

	// The inner error is still reachable through the chain.
	fmt.Println(errors.Is(err, errTimeout))

	// Recover the structured fields.
	var exc ex.Exception
	if errors.As(err, &exc) {
		fmt.Printf("code=%s id=%d message=%q\n", exc.Code(), exc.ID(), exc.Message())
	}
}
```

Output:

```text
loading user: connection timeout
true
code=ApplicationFailure id=500 message="loading user"
```

## API

### `type ExType int`

The failure category. The predefined values start at 1; `ExType(0)` is
reserved.

```go
const (
	ExTypeIncorrectData      ExType = iota + 1 // data is invalid, missing or conflicting
	ExTypeLoginRequired                        // the action requires authentication
	ExTypePermissionDenied                     // the action requires further permission(s)
	ExTypeApplicationFailure                   // the application tried to perform an invalid action
)
```

`func (et ExType) String() string` returns `IncorrectData`,
`LoginRequired`, `PermissionDenied`, `ApplicationFailure`, `Invalid(0)` for
the zero value, and `Unknown(N)` for any other value.

Any positive int works as a custom code:

```go
const ExTypeQuotaExceeded ex.ExType = 100

a := ex.New(ExTypeQuotaExceeded, 429, "monthly quota used up")
b := ex.New(ex.ExType(1), 400, "same as ExTypeIncorrectData")
c := ex.New(ex.ExType(0), 500, "zero code")

fmt.Println(a.Code(), a.Code() == ExTypeQuotaExceeded) // Unknown(100) true
fmt.Println(b.Code(), b.Code() == ex.ExTypeIncorrectData) // IncorrectData true
fmt.Println(c.Code()) // Invalid(0)
```

### `type Exception`

An immutable value: no method changes the receiver, so an `Exception` is
safe to share between goroutines.

| Function or method | Returns |
|--------------------|---------|
| `func New(code ExType, id int, message string) Exception` | A new Exception with no inner error. `id` is typically an HTTP status or an application error number. |
| `func (e Exception) Code() ExType` | The category. |
| `func (e Exception) ID() int` | The numeric ID. |
| `func (e Exception) Message() string` | The message, without the inner error. |
| `func (e Exception) InnerError() error` | The wrapped error, or nil. |
| `func (e Exception) WithInnerError(err error) Exception` | A copy with `err` as the inner error (nil clears it); `e` is unchanged. |
| `func (e Exception) Error() string` | See below. |
| `func (e Exception) Unwrap() error` | The inner error, for `errors.Is`, `errors.As` and `errors.Unwrap`. |
| `func (e Exception) Is(target error) bool` | See below. |

**`Error()`** returns `"message: inner"` when both the message and the inner
error's text are non-empty, the inner error's text alone when the message is
empty, and otherwise the message alone (so never a leading or trailing
colon). An inner error whose text is empty is still returned by `Unwrap`
and `InnerError`.

**`Is(target)`** is what `errors.Is` calls at each Exception in a chain. It
returns true when `target` is an `Exception` with the same `Code()` and
`ID()`; the message and inner error are not compared. For any other target
it returns false, and `errors.Is` carries on down the chain, so plain
sentinel errors wrapped inside an Exception are still found. This makes an
Exception usable as a sentinel:

```go
// errors.Is matches any Exception with the same Code and ID.
var ErrNotFound = ex.New(ex.ExTypeIncorrectData, 404, "not found")

func find(name string) error {
	return ex.New(ex.ExTypeIncorrectData, 404, "user "+name+" not found")
}

err := fmt.Errorf("handler: %w", find("ada"))

fmt.Println(errors.Is(err, ErrNotFound))                                         // true: same Code and ID; message ignored
fmt.Println(errors.Is(err, ex.New(ex.ExTypeIncorrectData, 400, "not found")))    // false: different ID
fmt.Println(errors.Is(err, ex.New(ex.ExTypePermissionDenied, 404, "not found"))) // false: different Code
```

`Exception` cannot be compared with `==` (it does not compile). The inner
error may be of a type that panics when compared, so comparison goes
through `Is` instead.

## Error chains

An inner error can itself be an `Exception`:

```go
rootCause := errors.New("network timeout")
middle := ex.New(ex.ExTypeApplicationFailure, 503, "service unavailable").
	WithInnerError(rootCause)
top := ex.New(ex.ExTypeIncorrectData, 400, "request failed").
	WithInnerError(middle)

fmt.Println(top)                       // request failed: service unavailable: network timeout
fmt.Println(errors.Is(top, rootCause)) // true

// errors.As stops at the first Exception in the chain: the top one.
var first ex.Exception
if errors.As(top, &first) {
	fmt.Printf("Top-level exception: %s\n", first.Message()) // Top-level exception: request failed
}

// To reach a deeper Exception, keep unwrapping.
for err := error(top); err != nil; err = errors.Unwrap(err) {
	var exc ex.Exception
	if errors.As(err, &exc) && exc.Code() == ex.ExTypeApplicationFailure {
		fmt.Printf("Found %s %d: %s\n", exc.Code(), exc.ID(), exc.Message()) // Found ApplicationFailure 503: service unavailable
		break
	}
}
```

## Performance

Measured with `go test -bench . -benchmem -run '^$' -count 1` on an Intel
Core Ultra 9 275HX, Go 1.26.0, linux/amd64. Each result is stored in a
package-level variable so the compiler cannot remove the work.

| Benchmark | ns/op | B/op | allocs/op |
|-----------|------:|-----:|----------:|
| `New`, kept as an `Exception` | 0.83 | 0 | 0 |
| `New`, returned as `error` | 25.3 | 64 | 1 |
| `New(...).WithInnerError(err)`, returned as `error` | 29.2 | 64 | 1 |
| `Error()`, no inner error | 1.42 | 0 | 0 |
| `Error()`, with inner error | 31.9 | 48 | 1 |
| `Unwrap()` | 0.76 | 0 | 0 |
| `Code`, `ID`, `Message`, `InnerError` together | 2.68 | 0 | 0 |
| `errors.Is(exc, target)` | 48.6 | 128 | 2 |
| `errors.As(exc, &target)` | 94.2 | 128 | 2 |
| For comparison: `errors.New`, returned as `error` | 14.5 | 16 | 1 |
| For comparison: `fmt.Errorf("...: %w", err)` | 81.7 | 80 | 2 |

Creating an Exception does not allocate while it stays a concrete value,
but returning it as an `error` moves it to the heap (one 64-byte
allocation), as with any struct error type. `errors.Is` and `errors.As`
allocate because their arguments are converted to interfaces.

## Non-goals and limitations

- **No stack traces.** An Exception records what failed, not where.
- **No formatting verbs.** There is no `Format` method; `%v`, `%s` and `%+v`
  all print `Error()`.
- **`errors.As` finds the outermost Exception.** To find a deeper one, walk
  the chain as shown above.
- **`Is` compares Code and ID only.** Two Exceptions with different
  messages but the same Code and ID match.

## License

MIT. See [LICENSE](LICENSE).
