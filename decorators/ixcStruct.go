package decorators

import (
	"encoding/json"
	"fmt"
	"reflect"
	"unsafe"
)

func Printable(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("print value: %w", err)
	}
	return string(data), nil
}

func ToMap[T any](p *T) map[string]any {
	if p == nil {
		return nil
	}

	cp := reflect.New(reflect.TypeOf(*p)).Elem()
	cp.Set(reflect.ValueOf(*p))

	t := cp.Type()
	result := make(map[string]any, t.NumField())

	for i := 0; i < t.NumField(); i++ {
		f := cp.Field(i)
		if !t.Field(i).IsExported() {
			f = reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
		}
		result[t.Field(i).Name] = f.Interface()
	}
	return result
}

func ToJSON[T any](p *T) ([]byte, error) {
	return json.Marshal(ToMap(p))
}

type UnmarshalError struct{}

func (u *UnmarshalError) Error() string {
	return "Error in processing of Unmarshall"
}

func ToClass(model interface{}, request []byte) (interface{}, error) {
	newModel := model
	err := json.Unmarshal(request, model)
	if err != nil {
		return nil, &UnmarshalError{}
	}
	return newModel, nil
}
