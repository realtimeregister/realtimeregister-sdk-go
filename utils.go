// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"fmt"
	"reflect"
)

// isNil reports whether i is nil, or a nil pointer, map, slice, channel, function or interface.
func isNil(i interface{}) bool {
	if i == nil {
		return true
	}
	switch reflect.TypeOf(i).Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Ptr, reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		return reflect.ValueOf(i).IsNil()
	case reflect.Array:
		return reflect.ValueOf(i).IsZero()
	}
	return false
}

func reportError(format string, a ...interface{}) error {
	return fmt.Errorf(format, a...)
}
