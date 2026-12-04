package searchUtils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"orm_ixc_go/enums"
	"orm_ixc_go/utils"
	"orm_ixc_go/decorators"
)

type GridParam struct{
	searchField 	string
	oper			enums.Opers
	query			interface{}
	logicOperator	enums.LogicOpers
	secondParameter	*string
}

func (g *GridParam) ToJson()([]byte, error){
	if g.secondParameter == nil{
		return json.Marshal(g)
	}
	type GridParamWithoutSecond struct{
		SearchField		string 				`json:"searchField"` 
		Oper			enums.Opers 		`json:"oper"` 
		Query			interface{} 		`json:"query"` 
		LogicOperator	enums.LogicOpers 	`json:"logicOperator"`
	}
	return json.Marshal(&GridParamWithoutSecond{
		SearchField: g.searchField,
		Oper: g.oper,
		Query: g.query,
		LogicOperator: g.logicOperator,
	})
}

func (g *GridParam) ToString() string {
	gridMap := decorators.ToMap(g)
    b := new(bytes.Buffer)
	aux := map[string]interface{}{}
	for k, v := range gridMap{
		aux[k] = utils.ToString(v)
	}
    for key, value := range aux {
        fmt.Fprintf(b, "%s=\"%s\"\n", key, value)
    }
    return b.String()
}

func NewGridParam(
	searchField string,
	oper enums.Opers,
	query interface{},
	logicOperator enums.LogicOpers,
	secondParameter *string,
	)*GridParam{
		return &GridParam{
			searchField: searchField,
			oper: oper,
			query: query,
			logicOperator: logicOperator,
			secondParameter: secondParameter,
		}

	}