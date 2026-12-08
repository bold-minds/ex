# CHANGELOG

## v1.1.2 - Docs, CI and benchmarks (2026-12-08)

- README rewritten: title "ex — structured, chainable errors for Go";
  every example compiles and shows its real output (the custom-code
  example declared `exc` three times, and the `ExType` const block did not
  compile); `Exception.Is` and its Code+ID matching documented; the
  `errors.As` example now says it returns the top-level Exception; the
  performance section re-measured with the CPU and Go version named.
- Benchmarks store their results in package-level variables. Several
  assigned to `_`, so the compiler removed the work and they reported
  about 0.1 ns/op. New benchmarks show the cost of returning an Exception
  as an `error`.
- Package doc comment added.
- CI is the shared bold-minds workflow: lint (gofmt, go vet, go mod tidy,
  golangci-lint v2.15.0), tests on Linux, macOS and Windows with Go 1.24
  and stable Go, a coverage floor, govulncheck, and CodeQL. Removed
  `scripts/validate.sh` and `.vscode/`.
- No change to the library's behaviour.

## v1.1.1 - Code-review fixes (2026-12-08)

- `Error()` with an empty message and an inner error returns the inner
  error's text instead of `": inner"`.
- `Exception.Is` added: `errors.Is` matches two Exceptions when Code and
  ID are equal, instead of comparing whole structs.
- `Exception` is no longer comparable with `==` (a zero-size `[0]func()`
  field). Before, `errors.Is` compared Exceptions with `==` first, which
  panicked when the inner error's type was not comparable.
- `ExType(0)` documented as reserved; `String()` returns `Invalid(0)` for
  it and no longer uses `fmt`.
- The unused `Err` interface removed; compile-time checks that
  `Exception` implements `error`, `Unwrap` and `Is`.
- Tests for the edge cases above, deep chains and concurrent use
  (coverage 100%).
- README: the "zero-allocation" claim replaced with a note on the
  allocation when an Exception is returned as an `error`.
- CI: coverage badge from a gist instead of badge files committed to the
  repository; CodeQL on push, pull request and weekly; golangci-lint v2
  configuration; dependency updates (testify v1.12.0).

## v1.1.0 - Performance Optimizations (2025-08-10)

- `Error()` with an inner error uses string concatenation instead of
  `fmt.Sprintf`, which allocates less.
- Benchmark tests added.
- Documented that any int can be used as a code: `ex.ExType(42)`.
- Badge automation and repository standardization scripts.

## v1.0.0 - Initial Release (2025-08-07)

First stable release of the `ex` Go exception library.

- `Exception` with a code (`ExType`), a numeric ID, a message and an
  optional inner error; works with `errors.Is` and `errors.As`.
- Four predefined categories: `ExTypeIncorrectData`,
  `ExTypeLoginRequired`, `ExTypePermissionDenied`,
  `ExTypeApplicationFailure`.
- Immutable value type; `WithInnerError` returns a copy.
- Tests with race detection, a validation script and IDE configuration.
