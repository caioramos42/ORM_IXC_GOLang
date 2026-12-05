package mappers

import (
	"reflect"
	"strings"
	"orm_ixc_go/enums"
	"orm_ixc_go/model/searchUtils"
	"orm_ixc_go/utils"
)

type DefinedField[T any] struct {
	Name  string
	Value T
	Type  reflect.Type
}

func (f *DefinedField[T]) Get() T {
	return f.Value
}

type Field[T any] struct {
	Name  string
	Value T
}

func NewField[T any](name string, value T) *Field[T] {
	return &Field[T]{
		Name:  name,
		Value: value,
	}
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

func (f *Field[T]) searchModel(operator enums.Opers, query interface{}, secondParameter *string) *searchUtils.SearchModel {
	return searchUtils.NewSearchModel(
		f.Name,
		[]interface{}{query},
		operator,
		nil,
		"",
		0,
		0,
		enums.ASC,
		secondParameter,
	)
}

func (f *Field[T]) MoreThan(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.MORETHAN, value, nil)
}

func (f *Field[T]) MoreThanEquals(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.MORETHANEQUALS, value, nil)
}

func (f *Field[T]) LastThan(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.LASTTHAN, value, nil)
}

func (f *Field[T]) LastThanEqual(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.LASTTHANEQUALS, value, nil)
}

func (f *Field[T]) Equals(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.EQUALS, value, nil)
}

func (f *Field[T]) Different(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.DIFFERENT, value, nil)
}

func (f *Field[T]) Like(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.LIKE, value, nil)
}

func (f *Field[T]) NotLike(value T) *searchUtils.SearchModel {
	return f.searchModel(enums.NOTLIKE, value, nil)
}

func (f *Field[T]) In(values ...T) *searchUtils.SearchModel {
	formattedValues := make([]string, len(values))
	for i, value := range values {
		formattedValues[i] = utils.ToString(value)
	}
	return f.searchModel(enums.IN, strings.Join(formattedValues, ","), nil)
}

func (f *Field[T]) NotIn(values ...T) *searchUtils.SearchModel {
	formattedValues := make([]string, len(values))
	for i, value := range values {
		formattedValues[i] = utils.ToString(value)
	}
	return f.searchModel(enums.NOTIN, strings.Join(formattedValues, ","), nil)
}

func (f *Field[T]) Between(first, second T) *searchUtils.SearchModel {
	formattedSecond := utils.ToString(second)
	return f.searchModel(enums.BETWEEN, first, &formattedSecond)
}

func (f *Field[T]) NotBetween(first, second T) *searchUtils.SearchModel {
	formattedSecond := utils.ToString(second)
	return f.searchModel(enums.NOTBETWEEN, first, &formattedSecond)
}
