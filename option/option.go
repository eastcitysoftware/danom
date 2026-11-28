// Package option provides Option[T], a type-safe representation of an
// optional value. Some represents an explicitly present value, while None
// represents absence; the zero value of Option[T] is None.
//
// Option methods support matching, mapping, binding, filtering, defaults, and
// side effects without requiring callers to use sentinel values.
package option

import "fmt"

// Option represents a value that may or may not be present.
type Option[T any] struct {
	some  bool
	value T
}

// Some creates an Option that contains val.
func Some[T any](val T) Option[T] {
	return Option[T]{some: true, value: val}
}

// None creates an Option with no value.
func None[T any]() Option[T] {
	return Option[T]{some: false}
}

// Of creates a Some containing val when b is true, or a None otherwise.
func Of[T any](val T, b bool) Option[T] {
	if b {
		return Some(val)
	}

	return None[T]()
}

// IsSome reports whether the Option contains a value.
func (o Option[T]) IsSome() bool {
	return o.some == true
}

// IsNone reports whether the Option has no value.
func (o Option[T]) IsNone() bool {
	return o.some == false
}

// Value returns the value and true when the Option is Some.
// Otherwise, it returns the zero value of T and false.
func (o Option[T]) Value() (T, bool) {
	if o.IsSome() {
		return o.value, true
	}

	var zero T
	return zero, false
}

// DefaultValue returns the Option's value, or d when it is None.
func (o Option[T]) DefaultValue(d T) T {
	if value, ok := o.Value(); ok {
		return value
	}
	return d
}

// DefaultWith returns the Option's value, or calls fn when it is None.
func (o Option[T]) DefaultWith(fn func() T) T {
	if value, ok := o.Value(); ok {
		return value
	}
	return fn()
}

// OrElse returns o when it is Some, or ifNone otherwise.
func (o Option[T]) OrElse(ifNone Option[T]) Option[T] {
	if o.IsNone() {
		return ifNone
	}
	return o
}

// OrElseWith returns o when it is Some, or calls ifNone otherwise.
func (o Option[T]) OrElseWith(ifNone func() Option[T]) Option[T] {
	if o.IsNone() {
		return ifNone()
	}
	return o
}

// Tap calls fn with the value when o is Some, then returns o unchanged.
func (o Option[T]) Tap(fn func(T)) Option[T] {
	if value, ok := o.Value(); ok {
		fn(value)
	}

	return o
}

// Filter returns o when it is Some and its value satisfies pred; otherwise it returns None.
func (o Option[T]) Filter(pred func(T) bool) Option[T] {
	if value, ok := o.Value(); ok && pred(value) {
		return Some(value)
	}
	return None[T]()
}

// Do calls the handler for the state of o.
func (o Option[T]) Do(some func(T), none func()) {
	if value, ok := o.Value(); ok {
		some(value)
	} else {
		none()
	}
}

// Iter calls fn with the value when o is Some.
func (o Option[T]) Iter(fn func(T)) {
	if value, ok := o.Value(); ok {
		fn(value)
	}
}

// Match calls some with the value when o is Some, or calls none otherwise.
func (o Option[T]) Match[U any](some func(T) U, none func() U) U {
	if value, ok := o.Value(); ok {
		return some(value)
	}

	return none()
}

// Bind applies fn to the value in o, or returns None when o is None.
func (o Option[T]) Bind[U any](fn func(T) Option[U]) Option[U] {
	return o.Match(fn, None[U])
}

// Map transforms the value in o, or returns None when o is None.
func (o Option[T]) Map[U any](fn func(T) U) Option[U] {
	return o.Bind(func(t T) Option[U] {
		return Some(fn(t))
	})
}

// Apply applies an optional function to an optional value.
func Apply[T any, U any](o Option[T], fn Option[func(T) U]) Option[U] {
	return fn.Bind(func(f func(T) U) Option[U] {
		return o.Map(f)
	})
}

// Flatten converts a nested Option into a single Option.
func Flatten[T any](o Option[Option[T]]) Option[T] {
	if value, ok := o.Value(); ok {
		return value
	}

	return None[T]()
}

// String returns a readable representation of the option.
func (o Option[T]) String() string {
	if o.IsNone() {
		return "None"
	}

	v, _ := o.Value()
	return fmt.Sprintf("Some(%v)", v)
}

// IsZero reports whether the Option is None.
func (o Option[T]) IsZero() bool {
	return o.IsNone()
}
