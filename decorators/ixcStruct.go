package decorators

import (
	"reflect"
	"encoding/json"
	"unsafe"
)	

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

// ToJSON é a lógica central; cada struct só delega para ela.
func ToJSON[T any](p *T) ([]byte, error) {
	return json.Marshal(ToMap(p))
}

type UnmarshalError struct{}

func(u * UnmarshalError) Error() string{
	return "Error in processing of Unmarshall"
}

func ToClass(model interface{}, request []byte) (interface{}, error){
	newModel := model
	err := json.Unmarshal(request, model)
	if err != nil {
		return newModel, nil
	}
	return nil, new(UnmarshalError)

}