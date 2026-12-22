package basetable

import (
	"encoding/json"
	"testing"

	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type rawRecordsManager struct {
	records []json.RawMessage
}

func (m rawRecordsManager) Select(*searchUtils.SearchModel) ([]json.RawMessage, error) {
	return m.records, nil
}

type ixcResponseModel struct {
	ID         int     `json:"id"`
	Ativo      bool    `json:"ativo"`
	Amount     float64 `json:"amount"`
	OptionalID *int    `json:"optional_id"`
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

func TestSelectByFilterDecodesEmptyOptionalIXCNumberAsNil(t *testing.T) {
	context := NewContext("motivo", &ixcResponseModel{}, rawRecordsManager{
		records: []json.RawMessage{
			json.RawMessage(`{"id":"42","optional_id":""}`),
		},
	})

	results, err := context.SelectByFilter(&searchUtils.SearchModel{})
	if err != nil {
		t.Fatalf("SelectByFilter() error = %v", err)
	}
	if got := results[0].OptionalID; got != nil {
		t.Errorf("OptionalID = %v; want nil for an empty IXC value", *got)
	}
}

func TestContextPrintableFormatsPointerValues(t *testing.T) {
	type printableModel struct {
		ID   *int    `json:"id"`
		Name *string `json:"name"`
	}
	id := 42
	name := "radusuarios"
	context := NewContext("radusuarios", &printableModel{
		ID:   &id,
		Name: &name,
	}, nil)

	got, err := context.Printable(context.Get())
	if err != nil {
		t.Fatalf("Printable() error = %v", err)
	}
	if want := `{"id":42,"name":"radusuarios"}`; got != want {
		t.Errorf("Printable() = %s; want %s", got, want)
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
