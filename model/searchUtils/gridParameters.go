package searchUtils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/caioramos42/ORM_IXC_GOLang/decorators"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/utils"
)

type GridParam struct {
	searchField     string
	oper            enums.Opers
	query           interface{}
	logicOperator   enums.LogicOpers
	secondParameter *string
}

func (g GridParam) ToJson() ([]byte, error) {
	type GridParamJSON struct {
		SearchField     string           `json:"TB"`
		Oper            enums.Opers      `json:"OP"`
		LogicOperator   enums.LogicOpers `json:"C"`
		Query           interface{}      `json:"P"`
		SecondParameter *string          `json:"P2,omitempty"`
	}
	return json.Marshal(&GridParamJSON{
		SearchField:     g.searchField,
		Oper:            g.oper,
		LogicOperator:   g.logicOperator,
		Query:           g.query,
		SecondParameter: g.secondParameter,
	})
}

func (g GridParam) MarshalJSON() ([]byte, error) {
	return g.ToJson()
}

func (g GridParam) ToString() string {
	gridMap := decorators.ToMap(&g)
	b := new(bytes.Buffer)
	aux := map[string]interface{}{}
	for k, v := range gridMap {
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
) *GridParam {
	return &GridParam{
		searchField:     searchField,
		oper:            oper,
		query:           query,
		logicOperator:   logicOperator,
		secondParameter: secondParameter,
	}

}
