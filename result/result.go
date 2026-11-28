// Package result provides Result[T, E], a type-safe representation of an
// operation that either succeeds with a value (Ok) or fails with an expected
// outcome (Error). E can be any error or value type; it does not have to
// implement Go's error interface.
//
// Result methods support matching, mapping, binding, filtering, defaults, and
// side effects while preserving the success or error state.
package result

// Result represents either a value of type T or an error value of type E.
type Result[T any, E any] struct {
	ok    bool
	value T
	error E
}

// Ok creates a Result that contains t.
func Ok[E any, T any](val T) Result[T, E] {
	var zero E
	return Result[T, E]{true, val, zero}
}

// Error creates a Result that contains e.
func Error[T any, E any](e E) Result[T, E] {
	var zero T
	return Result[T, E]{false, zero, e}
}

// Of creates an Ok containing val when e is nil, or an Error containing e otherwise.
func Of[T any](val T, e error) Result[T, error] {
	if e != nil {
		return Error[T](e)
	}
	return Ok[error](val)
}

// IsOk reports whether the Result contains a success value.
func (r Result[T, E]) IsOk() bool {
	return r.ok == true
}

// IsError reports whether the Result contains an error.
func (r Result[T, E]) IsError() bool {
	return r.ok == false
}

// Value returns the success value and true when the Result is Ok.
// Otherwise, it returns the zero value of T and false.
func (r Result[T, E]) Value() (T, bool) {
	if r.IsOk() {
		return r.value, true
	}

	var zero T
	return zero, false
}

// ErrorValue returns the error value and true when the Result is an Error.
// Otherwise, it returns the zero value of E and false.
func (r Result[T, E]) ErrorValue() (E, bool) {
	if r.IsError() {
		return r.error, true
	}

	var zero E
	return zero, false
}

// DefaultValue returns the success value, or d when the Result is an Error.
func (r Result[T, E]) DefaultValue(d T) T {
	if value, ok := r.Value(); ok {
		return value
	}
	return d
}

// DefaultWith returns the success value, or calls fn when the Result is an Error.
func (r Result[T, E]) DefaultWith(fn func() T) T {
	if value, ok := r.Value(); ok {
		return value
	}
	return fn()
}

// OrElse returns o when it is Ok, or ifError otherwise.
func (r Result[T, E]) OrElse(ifError Result[T, E]) Result[T, E] {
	if r.IsError() {
		return ifError
	}

	return r
}

// OrElseWith returns o when it is Ok, or calls ifError otherwise.
func (r Result[T, E]) OrElseWith(ifError func() Result[T, E]) Result[T, E] {
	if r.IsError() {
		return ifError()
	}

	return r
}

// Tap calls fn with the success value, then returns o unchanged.
func (r Result[T, E]) Tap(fn func(T)) Result[T, E] {
	if value, ok := r.Value(); ok {
		fn(value)
	}

	return r
}

// Filter returns r when it is Ok and its value satisfies pred; otherwise it returns an Error containing ifError.
// If r is already an Error, it is returned unchanged.
func (r Result[T, E]) Filter(pred func(T) bool, ifError E) Result[T, E] {
	if errValue, err := r.ErrorValue(); err {
		return Error[T](errValue)
	}

	if value, ok := r.Value(); ok && pred(value) {
		return Ok[E](value)
	}

	return Error[T](ifError)
}

// Do calls the handler for the state of r.
func (r Result[T, E]) Do(ok func(T), error func(E)) {
	if value, isOk := r.Value(); isOk {
		ok(value)
	} else {
		err, _ := r.ErrorValue()
		error(err)
	}
}

// Iter calls fn with the success value when r is Ok.
func (r Result[T, E]) Iter(fn func(T)) {
	if value, isOk := r.Value(); isOk {
		fn(value)
	}
}

// IterError calls fn with the error value when r is Error.
func (r Result[T, E]) IterError(fn func(E)) {
	if errValue, err := r.ErrorValue(); err {
		fn(errValue)
	}
}

// Match calls the handler for the state of r and returns its result.
func (r Result[T, E]) Match[U any](ok func(T) U, error func(E) U) U {
	if value, isOk := r.Value(); isOk {
		return ok(value)
	}

	err, _ := r.ErrorValue()
	return error(err)
}

// Bind applies fn to the success value, or preserves the error value.
func (r Result[T, E]) Bind[U any](fn func(T) Result[U, E]) Result[U, E] {
	return r.Match(fn, Error[U, E])
}

// Map transforms the success value, or preserves the error value.
func (r Result[T, E]) Map[U any](fn func(T) U) Result[U, E] {
	return r.Bind(func(x T) Result[U, E] {
		return Ok[E](fn(x))
	})
}

// MapError transforms the error value, or preserves the success value.
func MapError[T any, E any, U any](r Result[T, E], fn func(E) U) Result[T, U] {
	return r.Match(Ok[U], func(e E) Result[T, U] {
		return Error[T, U](fn(e))
	})
}

// Apply applies a successful function to a successful value.
func Apply[T any, E any, U any](r Result[T, E], fn Result[func(T) U, E]) Result[U, E] {
	return fn.Bind(func(f func(T) U) Result[U, E] {
		return r.Map(f)
	})
}

// Flatten converts a nested Result into a single Result.
func Flatten[T any, E any](r Result[Result[T, E], E]) Result[T, E] {
	if value, ok := r.Value(); ok {
		return value
	}

	err, _ := r.ErrorValue()
	return Error[T, E](err)
}
