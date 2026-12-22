package searchUtils

import (
	"encoding/json"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils/searchInterfaces"
	"testing"
)

type testContextModel struct {
	table string
}

type testInnerField[T any] struct {
	name  string
	value T
}

func (f testInnerField[T]) FieldName() string {
	return f.name
}

func (f testInnerField[T]) Get() T {
	return f.value
}

func (c *testContextModel) GetTable() string {
	return c.table
}

func (c *testContextModel) ToJson() ([]byte, error) {
	return json.Marshal(map[string]string{"table": c.table})
}

func (c *testContextModel) ToClass() (interface{}, error) {
	return c, nil
}

func (c *testContextModel) Printable(value any) (string, error) {
	data, err := json.Marshal(value)
	return string(data), err
}

func TestCheckTypeOfQuery(t *testing.T) {
	got, err := checkTypeOfQuery([]interface{}{"Jo", "ao"})
	if err != nil {
		t.Fatalf("checkTypeOfQuery() error = %v", err)
	}
	if got != "Joao" {
		t.Errorf("checkTypeOfQuery() = %q; want Joao", got)
	}
}

func TestCheckTypeOfQueryRejectsEmptyAndMixedTypes(t *testing.T) {
	if _, err := checkTypeOfQuery(nil); err == nil {
		t.Error("checkTypeOfQuery(nil) should return an error")
	}
	if _, err := checkTypeOfQuery([]interface{}{1, "2"}); err == nil {
		t.Error("checkTypeOfQuery() should reject mixed types")
	}
}

func TestNewSearchModel(t *testing.T) {
	context := &testContextModel{table: "cliente"}
	second := "2024"
	search := NewSearchModel(
		"id",
		[]interface{}{10},
		enums.BETWEEN,
		context,
		"id",
		50,
		2,
		enums.DESC,
		&second,
	)

	if got, want := search.SearchField, "cliente.id"; got != want {
		t.Errorf("SearchField = %q; want %q", got, want)
	}
	if got, want := search.SortName, "cliente.id"; got != want {
		t.Errorf("SortName = %q; want %q", got, want)
	}
	if got, want := search.Query, "10"; got != want {
		t.Errorf("Query = %q; want %q", got, want)
	}
	if got, want := search.GetTable(), "cliente"; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}
}

func TestSearchModelAppendAndToJson(t *testing.T) {
	search := NewSearchModel(
		"cliente.id",
		[]interface{}{1},
		enums.EQUALS,
		nil,
		"",
		25,
		3,
		enums.ASC,
		nil,
	)
	search.AppendGridParams(*NewGridParam("cliente.ativo", enums.EQUALS, true, enums.AND, nil))

	data, err := search.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["qtype"] != "cliente.id" {
		t.Errorf("qtype = %v; want cliente.id", got["qtype"])
	}
	if got["query"] != "1" {
		t.Errorf("query = %v; want 1", got["query"])
	}
	if got["page"] != "3" {
		t.Errorf("page = %v; want 3", got["page"])
	}
	if got["rp"] != "25" {
		t.Errorf("rp = %v; want 25", got["rp"])
	}
	if got["sortname"] != "id" {
		t.Errorf("sortname = %v; want id", got["sortname"])
	}
	if _, ok := got["grid_param"]; !ok {
		t.Error("ToJson() should include grid_param")
	}
	gridParams, ok := got["grid_param"].(string)
	if !ok {
		t.Fatalf("grid_param type = %T; want string", got["grid_param"])
	}
	var decodedGridParams []map[string]interface{}
	if err := json.Unmarshal([]byte(gridParams), &decodedGridParams); err != nil {
		t.Fatalf("grid_param is not a JSON-encoded list: %v", err)
	}
	if got, want := decodedGridParams[0]["TB"], "cliente.ativo"; got != want {
		t.Errorf("grid_param TB = %v; want %q", got, want)
	}
}

func TestSearchModelAcceptsTypedInnerClause(t *testing.T) {
	search := NewSearchModel(
		"cliente.id",
		[]interface{}{1},
		enums.EQUALS,
		nil,
		"",
		25,
		1,
		enums.ASC,
		nil,
	)
	on := inner.NewInner[int, int](
		testInnerField[int]{name: "id"},
		testInnerField[int]{name: "cliente_id"},
	)
	search.Inner(&testContextModel{table: "cliente"}, on, search)
	if got, want := len(search.Inners), 1; got != want {
		t.Fatalf("Inner clauses = %d; want %d", got, want)
	}
}
