package logicoperators

import (
	"fmt"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils/searchInterfaces"
)

func AND(firstSearch *searchUtils.SearchModel, lastSearches ...*searchUtils.SearchModel) *searchUtils.SearchModel {
	if firstSearch == nil {
		return nil
	}

	combined := *firstSearch
	combined.GridParams = append([]inner.GridParams(nil), firstSearch.GridParams...)

	for i, condition := range lastSearches {
		if condition == nil {
			panic(fmt.Errorf("AND condition %d cannot be nil", i+2))
		}

		combined.AppendGridParams(*searchUtils.NewGridParam(
			condition.SearchField,
			condition.Oper,
			condition.Query,
			enums.AND,
			condition.SecondParameter,
		))
		combined.AppendGridParams(condition.GridParams...)
	}

	return &combined
}
