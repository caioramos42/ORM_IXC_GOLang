package searchUtils

import (
	"encoding/json"
	"fmt"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	inner "github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils/searchInterfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/utils"
	"reflect"
	"strconv"
	"strings"
)

type ContextModel interface {
	GetTable() string
}

type SearchModel struct {
	SearchField     string
	Query           string
	Oper            enums.Opers
	ContextModel    ContextModel
	SortName        string
	Amount          int
	Page            int
	SortOrder       string
	SecondParameter *string
	Table           string
	Alias           string
	GridParams      []inner.GridParams
	Inners          []inner.Clause
}

var _ inner.ISearchModel = (*SearchModel)(nil)

func (s *SearchModel) GetTable() string {
	if s == nil {
		return ""
	}
	if s.ContextModel == nil {
		return s.Table
	}
	return s.ContextModel.GetTable()
}

func (s *SearchModel) AppendGridParams(gp ...inner.GridParams) {
	s.GridParams = append(s.GridParams, gp...)
}

func (s *SearchModel) ToJson() ([]byte, error) {
	type SearchModelDumped struct {
		Qtype     string `json:"qtype"`
		Query     string `json:"query"`
		Oper      string `json:"oper"`
		Page      string `json:"page"`
		Rp        string `json:"rp"`
		Sortname  string `json:"sortname"`
		Sortorder string `json:"sortorder"`
		GridParam string `json:"grid_param,omitempty"`
	}

	var gridParams string
	if len(s.GridParams) > 0 {
		serializedGridParams, err := json.Marshal(s.GridParams)
		if err != nil {
			return nil, fmt.Errorf("marshal grid parameters: %w", err)
		}
		gridParams = string(serializedGridParams)
	}

	dumped := &SearchModelDumped{
		Qtype:     s.SearchField,
		Query:     s.Query,
		Oper:      string(enums.Opers(s.Oper)),
		Page:      strconv.Itoa(s.Page),
		Rp:        strconv.Itoa(s.Amount),
		Sortname:  s.SortName,
		Sortorder: string(enums.Order(s.SortOrder)),
		GridParam: gridParams,
	}
	return json.Marshal(dumped)
}

func (s *SearchModel) Inner(ctx inner.Context, on inner.Clause, where inner.ISearchModel) {
	if s == nil || on == nil {
		return
	}
	on.SetContext(ctx)
	on.SetQuery(where)
	s.Inners = append(s.Inners, on)
}

type invalidType struct{}

func (i *invalidType) Error() string {
	return "Tipo Invalido, use outro tipo"
}

func checkTypeOfQuery(a []interface{}) (string, error) {
	if len(a) == 0 {
		return "", &invalidType{}
	}

	query_formated := utils.ToString(a[0])
	firstType := reflect.TypeOf(a[0])

	for i := 1; i < len(a); i++ {
		if firstType != reflect.TypeOf(a[i]) {
			return "", &invalidType{}
		}

		query_formated += utils.ToString(a[i])
	}

	return query_formated, nil
}

func NewSearchModel(
	searchField string,
	query []interface{},
	oper enums.Opers,
	contextModel ContextModel,
	sortName string,
	amount int,
	page int,
	sort_order enums.Order,
	secondParameter *string,
) *SearchModel {
	table := ""
	if contextModel != nil {
		table = contextModel.GetTable()
	}

	if table != "" && !strings.HasPrefix(searchField, table+".") {
		searchField = table + "." + searchField
	}

	if sortName == "" {
		sortName = "id"
	}
	if table != "" && !strings.HasPrefix(sortName, table+".") {
		sortName = table + "." + sortName
	}

	queryFormatted, err := checkTypeOfQuery(query)
	if err != nil {
		queryFormatted = ""
	}

	return &SearchModel{
		SearchField:     searchField,
		Query:           queryFormatted,
		Oper:            oper,
		ContextModel:    contextModel,
		SortName:        sortName,
		Amount:          amount,
		Page:            page,
		SortOrder:       string(sort_order),
		SecondParameter: secondParameter,
		Table:           table,
	}
}
