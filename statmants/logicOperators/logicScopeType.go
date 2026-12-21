package logicoperators

import(
	"orm_ixc_go/model/searchUtils"
)

type LogicFunctionsBase func(firstSearch *searchUtils.SearchModel, lastSearches ...*searchUtils.SearchModel) *searchUtils.SearchModel 

