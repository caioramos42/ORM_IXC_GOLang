package searchUtils

import (
	"encoding/json"
	"orm_ixc_go/enums"
	"orm_ixc_go/interfaces"
	"strings"
	"strconv"
	"fmt"
	"reflect"
)



type SearchModel struct{
	SearchField		string
	Query			string
	Oper			enums.Opers
	ContextModel	interfaces.IContextModel
	SortName 		string
	Amount 			int
	Page 			int
	Sort_order 		string
	SecondParameter *string
	Table			string
	Alias			string
}

func (s *SearchModel) GetTable() string{
	return s.ContextModel.GetTable()
}

func AppendGridParams(){
	
}

func (s * SearchModel) ToDict() ([]byte, error){
	type SearchModelDumped struct{
		qtype		string
		query		string
		oper		string
		page		string
		rp			string
		sortname 	string
		sortorder 	string
	}

	dumped := &SearchModelDumped{
		qtype: s.SearchField,
		query : s.Query,
		oper : string(enums.Opers(s.Oper)),
		page: strconv.Itoa(s.Page),
		rp: strconv.Itoa(s.Amount),
		sortname: s.SortName,
		sortorder: string(enums.Order(s.Sort_order)),
	}

	//TODO complete the gridparamenters formated

	return json.Marshal(dumped)
}


type invalidType struct{}

func (i *invalidType) Error() string{
	return "Tipo Invalido, use outro tipo"
}

func toString(a interface{}) string {
	switch v := a.(type) {
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)

	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)

	case float32:
		return strconv.FormatFloat(float64(v), 'f', 2, 32)

	case float64:
		return strconv.FormatFloat(v, 'f', 2, 64)

	case string:
		return v

	default:
		return fmt.Sprintf("%v", v)
	}
}

func checkTypeOfQuery(a []interface{}) (string, error) {
    if len(a) == 0 {
        return "", &invalidType{}
    }

    query_formated := toString(a[0])
    firstType := reflect.TypeOf(a[0])

    for i := 1; i < len(a); i++ {
        if firstType != reflect.TypeOf(a[i]) {
            return "", &invalidType{}
        }

        query_formated += toString(a[i])
    }

    return query_formated, nil
}

func NewSearchModel(
	searchField string,
	query []interface{},
	oper enums.Opers,
	contextModel interfaces.IContextModel,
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

	if sortName == ""{
		sortName = "id"
	}

	return &SearchModel{
		SearchField:     searchField,
		Query:           query,
		Oper:            oper,
		ContextModel:    contextModel,
		SortName:        sortName,
		Amount:          amount,
		Page:            page,
		Sort_order:      string(sort_order),
		SecondParameter: secondParameter,
		Table:           table,
	}
}
