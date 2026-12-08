package ex_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/bold-minds/ex"
)

// Results are stored in package-level sinks so the compiler cannot delete
// the work being measured. Assigning to `_` let it remove New and the
// accessors entirely, which is how 0.1 ns/op results appeared.
var (
	sinkExc  ex.Exception
	sinkErr  error
	sinkStr  string
	sinkBool bool
	sinkCode ex.ExType
	sinkInt  int
)

// New kept as a concrete Exception value.
func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkExc = ex.New(ex.ExTypeApplicationFailure, 500, "Internal server error")
	}
}

// New returned as an error, the way most code uses it: storing the struct
// in an interface moves it to the heap.
func BenchmarkNewAsError(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkErr = ex.New(ex.ExTypeApplicationFailure, 500, "Internal server error")
	}
}

// New with an inner error, returned as an error.
func BenchmarkNewWithInnerErrorAsError(b *testing.B) {
	innerErr := errors.New("database connection failed")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkErr = ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable").WithInnerError(innerErr)
	}
}

// Error() without an inner error returns the message as is.
func BenchmarkErrorSimple(b *testing.B) {
	exc := ex.New(ex.ExTypeApplicationFailure, 500, "Internal server error")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkStr = exc.Error()
	}
}

// Error() with an inner error builds "message: inner" in one concatenation.
func BenchmarkErrorWithInner(b *testing.B) {
	innerErr := errors.New("database connection failed")
	exc := ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable").WithInnerError(innerErr)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkStr = exc.Error()
	}
}

func BenchmarkUnwrap(b *testing.B) {
	innerErr := errors.New("database connection failed")
	exc := ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable").WithInnerError(innerErr)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkErr = exc.Unwrap()
	}
}

func BenchmarkAccessors(b *testing.B) {
	exc := ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkCode = exc.Code()
		sinkInt = exc.ID()
		sinkStr = exc.Message()
		sinkErr = exc.InnerError()
	}
}

func BenchmarkExTypeString(b *testing.B) {
	exType := ex.ExTypeApplicationFailure
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkStr = exType.String()
	}
}

// errors.Is with an Exception target. Both Exceptions are converted to
// error for the call.
func BenchmarkErrorsIs(b *testing.B) {
	target := ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable")
	innerErr := errors.New("database connection failed")
	exc := ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable").WithInnerError(innerErr)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkBool = errors.Is(exc, target)
	}
}

// errors.As into an Exception.
func BenchmarkErrorsAs(b *testing.B) {
	innerErr := errors.New("database connection failed")
	exc := ex.New(ex.ExTypeApplicationFailure, 500, "Service unavailable").WithInnerError(innerErr)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var target ex.Exception
		sinkBool = errors.As(exc, &target)
	}
}

// Error() and Unwrap down a chain of five Exceptions over a plain error.
func BenchmarkErrorChainTraversal(b *testing.B) {
	innerErr := errors.New("root cause")
	exc1 := ex.New(ex.ExTypeIncorrectData, 400, "Level 1").WithInnerError(innerErr)
	exc2 := ex.New(ex.ExTypeApplicationFailure, 500, "Level 2").WithInnerError(exc1)
	exc3 := ex.New(ex.ExTypeApplicationFailure, 500, "Level 3").WithInnerError(exc2)
	exc4 := ex.New(ex.ExTypeApplicationFailure, 500, "Level 4").WithInnerError(exc3)
	finalExc := ex.New(ex.ExTypeApplicationFailure, 500, "Level 5").WithInnerError(exc4)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		current := error(finalExc)
		for current != nil {
			sinkStr = current.Error()
			current = errors.Unwrap(current)
		}
	}
}

// For comparison: the standard library equivalents, also kept in sinks.
func BenchmarkStdErrorsNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkErr = errors.New("Internal server error")
	}
}

func BenchmarkStdFmtErrorf(b *testing.B) {
	innerErr := errors.New("database connection failed")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkErr = fmt.Errorf("Service unavailable: %w", innerErr)
	}
}
