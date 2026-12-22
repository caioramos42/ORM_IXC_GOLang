package inner

import (
	"fmt"
	"reflect"
)

type Field[T any] interface {
	Get() T
	FieldName() string
}

type Context interface {
	GetTable() string
}

type GridParams interface {
	ToJson() ([]byte, error)
	MarshalJSON() ([]byte, error)
	ToString() string
}

type Clause interface {
	InnerClause() (sourceField, targetField string, err error)
	SetContext(context Context)
	SetQuery(query ISearchModel)
	GetContext() Context
	GetQuery() ISearchModel
}

type ISearchModel interface {
	GetTable() string
	AppendGridParams(gp ...GridParams)
	ToJson() ([]byte, error)
	Inner(ctx Context, on Clause, where ISearchModel)
}

type Inner[T1, T2 any] struct {
	context Context
	Field1  Field[T1]
	Field2  Field[T2]
	query   ISearchModel
}

func NewInner[T1, T2 any](field1 Field[T1], field2 Field[T2]) *Inner[T1, T2] {
	return &Inner[T1, T2]{
		Field1: field1,
		Field2: field2,
	}
}

func (i *Inner[T1, T2]) InnerClause() (string, string, error) {
	if i == nil || isNil(i.Field1) || isNil(i.Field2) {
		return "", "", fmt.Errorf("inner clause requires both fields")
	}
	sourceField := i.Field1.FieldName()
	targetField := i.Field2.FieldName()
	if sourceField == "" || targetField == "" {
		return "", "", fmt.Errorf("inner clause fields must have names")
	}
	return sourceField, targetField, nil
}

func (i *Inner[T1, T2]) SetContext(context Context) {
	if i != nil {
		i.context = context
	}
}

func (i *Inner[T1, T2]) SetQuery(query ISearchModel) {
	if i != nil {
		i.query = query
	}
}

func (i *Inner[T1, T2]) GetContext() Context {
	if i == nil {
		return nil
	}
	return i.context
}

func (i *Inner[T1, T2]) GetQuery() ISearchModel {
	if i == nil {
		return nil
	}
	return i.query
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
