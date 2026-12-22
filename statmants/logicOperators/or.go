package logicoperators

import (
	"fmt"
	"orm_ixc_go/enums"
	"orm_ixc_go/model/searchUtils"
	inner "orm_ixc_go/model/searchUtils/searchInterfaces"
)

func OR(firstSearch *searchUtils.SearchModel, lastSearches ...*searchUtils.SearchModel) *searchUtils.SearchModel {
	if firstSearch == nil {
		return nil
	}

	combined := *firstSearch
	combined.GridParams = append([]inner.GridParams(nil), firstSearch.GridParams...)

	for i, condition := range lastSearches {
		if condition == nil {
			panic(fmt.Errorf("OR condition %d cannot be nil", i+2))
		}

		combined.AppendGridParams(*searchUtils.NewGridParam(
			condition.SearchField,
			condition.Oper,
			condition.Query,
			enums.OR,
			condition.SecondParameter,
		))
		combined.AppendGridParams(condition.GridParams...)
	}

	return &combined
}
