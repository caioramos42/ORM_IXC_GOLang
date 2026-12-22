package mappers

import (
	"fmt"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	searchInterfaces "github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils/searchInterfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/utils"
	"reflect"
	"strings"
)

type DefinedField[T any] struct {
	Name  string
	Value T
	Type  reflect.Type
}

func DefineField[T any](name string) *DefinedField[T] {
	return &DefinedField[T]{
		Name: name,
		Type: reflect.TypeFor[T](),
	}
}

func (f *DefinedField[T]) Get() T {
	return f.Value
}

func (f *DefinedField[T]) New(value T) *Field[T] {
	return &Field[T]{
		Name:       f.Name,
		Value:      value,
		definition: f,
	}
}

type Field[T any] struct {
	Name       string
	Value      T
	definition *DefinedField[T]
}

func NewField[T any](name string, value T) *Field[T] {
	return DefineField[T](name).New(value)
}

func NewInner[T1, T2 any](field1 *Field[T1], field2 *Field[T2]) *searchInterfaces.Inner[T1, T2] {
	return searchInterfaces.NewInner[T1, T2](field1, field2)
}

func (f *Field[T]) Get() T {
	return f.Value
}

func (f *Field[T]) FieldName() string {
	if f == nil {
		return ""
	}
	return f.Name
}

func (f *Field[T]) GetType() reflect.Type {
	if f.definition != nil {
		return f.definition.Type
	}
	return reflect.TypeFor[T]()
}

func (f *Field[T]) InitAny(name string, value any) error {
	if f == nil {
		return fmt.Errorf("cannot initialize nil field")
	}

	typedValue, ok := value.(T)
	if !ok {
		return fmt.Errorf("invalid type for field %s: got %T, want %s", name, value, reflect.TypeFor[T]())
	}

	*f = *NewField(name, typedValue)
	return nil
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
