package utils

import (
	"fmt"
	"reflect"
	"strconv"
)

type Stringer interface {
	ToString() string
}

func ToString(a interface{}) string {
	if stringer, ok := a.(Stringer); ok {
		return stringer.ToString()
	}

	value := reflect.ValueOf(a)
	for value.IsValid() && value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return "<nil>"
		}
		value = value.Elem()
		if value.CanInterface() {
			if stringer, ok := value.Interface().(Stringer); ok {
				return stringer.ToString()
			}
		}
	}
	if value.IsValid() && value.CanInterface() {
		a = value.Interface()
	}

	switch v := a.(type) {
	case Stringer:
		return v.ToString()

	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)

	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)

	case float32:
		return strconv.FormatFloat(float64(v), 'f', 2, 32)

	case float64:
		return strconv.FormatFloat(v, 'f', 2, 64)

	case string:
		return v

	default:
		return fmt.Sprintf("%v", v)
	}
}
