package basetable

import (
	"encoding/json"
	"testing"

	"orm_ixc_go/model/searchUtils"
)

type rawRecordsManager struct {
	records []json.RawMessage
}

func (m rawRecordsManager) Select(*searchUtils.SearchModel) ([]json.RawMessage, error) {
	return m.records, nil
}

type ixcResponseModel struct {
	ID     int     `json:"id"`
	Ativo  bool    `json:"ativo"`
	Amount float64 `json:"amount"`
}

func TestSelectByFilterDecodesIXCStringScalars(t *testing.T) {
	context := NewContext("motivo", &ixcResponseModel{}, rawRecordsManager{
		records: []json.RawMessage{
			json.RawMessage(`{"id":"42","ativo":"S","amount":"12.5"}`),
		},
	})

	results, err := context.SelectByFilter(&searchUtils.SearchModel{})
	if err != nil {
		t.Fatalf("SelectByFilter() error = %v", err)
	}
	if got, want := len(results), 1; got != want {
		t.Fatalf("SelectByFilter() returned %d records; want %d", got, want)
	}
	if results[0].ID != 42 || !results[0].Ativo || results[0].Amount != 12.5 {
		t.Errorf("decoded record = %+v; want ID 42, Ativo true, Amount 12.5", results[0])
	}
}

func TestSelectByFilterReportsInvalidIXCScalar(t *testing.T) {
	context := NewContext("motivo", &ixcResponseModel{}, rawRecordsManager{
		records: []json.RawMessage{
			json.RawMessage(`{"id":"not-an-int"}`),
		},
	})

	if _, err := context.SelectByFilter(&searchUtils.SearchModel{}); err == nil {
		t.Fatal("SelectByFilter() should return an error for an invalid integer value")
	}
}
