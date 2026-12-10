//go:build go1.18
// +build go1.18

package dd

import (
	"fmt"
	"reflect"
)

// DumpFunc is a function to dump you specified custom format.
type DumpFunc[T any] func(T, Writer)

// WithDumpFunc is an option to add function for customize specified type dump string.
func WithDumpFunc[T any](f DumpFunc[T]) OptionFunc {
	var v T
	typ := reflect.TypeOf(v)
	return func(o *options) {
		typs := fmt.Sprintf("%v", typ)
		o.convertibleTypes[typs] = dumpFunc(func(rv reflect.Value, w Writer) {
			f(rv.Interface().(T), w)
		})
	}
}

// WithDumpFunc is an option to add function for customize specified type dump string.
func WithDumpFuncString[T any](typs string, f DumpFunc[T]) OptionFunc {
	return func(o *options) {
		o.convertibleTypes[typs] = dumpFunc(func(rv reflect.Value, w Writer) {
			f(rv.Interface().(T), w)
		})
	}
}
