package logicoperators

import (
	"encoding/json"
	"testing"
	"orm_ixc_go/enums"
	"orm_ixc_go/model/searchUtils"
)

func TestANDSerializesAdditionalConditionsInGridParamString(t *testing.T) {
	first := searchUtils.NewSearchModel(
		"cliente.id", []interface{}{"10"}, enums.EQUALS, nil, "", 10, 1, enums.ASC, nil,
	)
	second := searchUtils.NewSearchModel(
		"cliente.ativo", []interface{}{"S"}, enums.EQUALS, nil, "", 10, 1, enums.ASC, nil,
	)

	combined, err := AND(first, second)
	if err != nil {
		t.Fatalf("AND() error = %v", err)
	}
	if len(first.GridParams) != 0 {
		t.Fatal("AND() modified the first search condition")
	}

	var request struct {
		GridParam string `json:"grid_param"`
	}
	data, err := combined.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}
	if err := json.Unmarshal(data, &request); err != nil {
		t.Fatalf("unmarshal search JSON: %v", err)
	}
	if request.GridParam == "" {
		t.Fatal("grid_param is empty")
	}

	var gridParams []map[string]interface{}
	if err := json.Unmarshal([]byte(request.GridParam), &gridParams); err != nil {
		t.Fatalf("grid_param should be a JSON-formatted string: %v", err)
	}
	if len(gridParams) != 1 {
		t.Fatalf("grid_param count = %d; want 1", len(gridParams))
	}
	if got, want := gridParams[0]["TB"], "cliente.ativo"; got != want {
		t.Errorf("grid_param TB = %v; want %q", got, want)
	}
	if got, want := gridParams[0]["C"], "AND"; got != want {
		t.Errorf("grid_param C = %v; want %q", got, want)
	}
}

func TestANDRejectsNilConditions(t *testing.T) {
	if _, err := AND(nil); err == nil {
		t.Error("AND(nil) should return an error")
	}

	first := searchUtils.NewSearchModel(
		"cliente.id", []interface{}{"10"}, enums.EQUALS, nil, "", 10, 1, enums.ASC, nil,
	)
	if _, err := AND(first, nil); err == nil {
		t.Error("AND with a nil condition should return an error")
	}
}
