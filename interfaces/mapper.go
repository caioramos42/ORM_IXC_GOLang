package interfaces

import (
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	"reflect"
)

type IMapper[T any] interface {
	Get() T
	GetType() reflect.Type
	InitAny(name string, value any) error
	GetName(value T) string
	searchModel(operator enums.Opers, query interface{}, secondParameter *string) *searchUtils.SearchModel
	MoreThan(value T) *searchUtils.SearchModel
	MoreThanEquals(value T) *searchUtils.SearchModel
	LastThan(value T) *searchUtils.SearchModel
	LastThanEqual(value T) *searchUtils.SearchModel
	Equals(value T) *searchUtils.SearchModel
	Different(value T) *searchUtils.SearchModel
	Like(value T) *searchUtils.SearchModel
	NotLike(value T) *searchUtils.SearchModel
	In(values ...T) *searchUtils.SearchModel
	NotIn(values ...T) *searchUtils.SearchModel
	Between(first, second T) *searchUtils.SearchModel
	NotBetween(first, second T) *searchUtils.SearchModel
	Inner(context IContextModel, field *IMapper[any], search *searchUtils.SearchModel)
}
