package mappers

import "reflect"

type DefinedField[T any] struct {
	Name  string
	Value T
	Type  reflect.Type
}

func (f *DefinedField[T]) Get() T {
	return f.Value
}

type Field[T any] struct {
	Value T
}

func (f *Field[T]) Get() T {
	return f.Value
}

func (f *Field[T]) GetType() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

func (f *Field[T]) GetName(value T) string {
	return reflect.TypeOf(value).Name()
}
