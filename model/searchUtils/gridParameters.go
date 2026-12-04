package searchUtils

import (
	"orm_ixc_go/enums"
	"encoding/json"
	"bytes"
	"fmt"
)

type GridParam struct{
	searchField 	string
	oper			enums.Opers
	query			interface{}
	logicOperator	string
	secondParameter	*string
}

func (g *GridParam) ToJson()([]byte, error){
	if g.secondParameter == nil{
		return json.Marshal(g)
	}
	type GridParamWithoutSecond struct{
		SearchField		string 		`json:"searchField"` 
		Oper			enums.Opers `json:"oper"` 
		Query			interface{} `json:"query"` 
		LogicOperator	string 		`json:"logicOperator"`
	}
	return json.Marshal(&GridParamWithoutSecond{
		SearchField: g.searchField,
		Oper: g.oper,
		Query: g.query,
		LogicOperator: g.logicOperator,
	})
}


func (g *GridParam) ToString(m map[string]string) string {
    b := new(bytes.Buffer)
    for key, value := range m {
        fmt.Fprintf(b, "%s=\"%s\"\n", key, value)
    }
    return b.String()
}


func NewGridParam(
	searchField string,
	oper enums.Opers,
	query interface{},
	logicOperator string,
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