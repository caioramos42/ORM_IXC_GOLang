package mappers

import "reflect"

type DefinedField[T any] struct {
	Name  string
	Value T
	Type reflect.Type
}

func (f *DefinedField[T]) Get() T {
	return f.Value
}

type Field [T any] struct {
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




func (m *motivoDeInclusaoModel) Equals(a interface{}){}
func (m *motivoDeInclusaoModel) NotEquals(a interface{}){}
func (m *motivoDeInclusaoModel) MoreThan(a interface{}){}
func (m *motivoDeInclusaoModel) MoreThanEquals(a interface{}){}
func (m *motivoDeInclusaoModel) LastThan(a interface{}){}
func (m *motivoDeInclusaoModel) LastThanEquals(a interface{}){}
func (m *motivoDeInclusaoModel) In(a interface{}){}
func (m *motivoDeInclusaoModel) NotIn(a interface{}){}
func (m *motivoDeInclusaoModel) Like(a interface{}){}
func (m *motivoDeInclusaoModel) NotLike(a interface{}){}
func (m *motivoDeInclusaoModel) Between(a interface{}){}
func (m *motivoDeInclusaoModel) NotBetween(a interface{}){}