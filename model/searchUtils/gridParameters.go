package searchUtils

import (
	"orm_ixc_go/enums"
	"encoding/json"
)

type GridParam struct{
	SearchField 	string
	Oper			enums.Opers
	Query			interface{}
	LogicOperator	string
	SecondParameter	*string
}

func (g *GridParam) ToDict()([]byte, error){
	if g.SecondParameter == nil{
		return json.Marshal(g)
	}
	type GridParamWithoutSecond struct{
		SearchField		string
		Oper			enums.Opers
		Query			interface{}
		LogicOperator	string
	}
	return json.Marshal(&GridParamWithoutSecond{
		SearchField: g.SearchField,
		Oper: g.Oper,
		Query: g.Query,
		LogicOperator: g.LogicOperator,
	})
}

func NewGridParam(
	searchField string,
	oper enums.Opers,
	query interface{},
	logicOperator string,
	secondParameter *string,
	)*GridParam{
		return &GridParam{
			SearchField: searchField,
			Oper: oper,
			Query: query,
			LogicOperator: logicOperator,
			SecondParameter: secondParameter,
		}

	}