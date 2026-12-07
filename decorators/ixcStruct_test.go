package decorators

import (
	"encoding/json"
	"testing"
)

type testModel struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type printableTestModel struct {
	ID     *int     `json:"id"`
	Name   *string  `json:"name"`
	Values []*int   `json:"values"`
}

func TestToMap(t *testing.T) {
	model := testModel{Name: "orm", Count: 3}
	got := ToMap(&model)

	if got["Name"] != "orm" {
		t.Errorf("ToMap()[Name] = %v; want orm", got["Name"])
	}
	if got["Count"] != 3 {
		t.Errorf("ToMap()[Count] = %v; want 3", got["Count"])
	}
}

func TestToJSON(t *testing.T) {
	model := testModel{Name: "orm", Count: 3}
	data, err := ToJSON(&model)
	if err != nil {
		t.Fatalf("ToJSON() error = %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["Name"] != "orm" {
		t.Errorf("JSON Name = %v; want orm", got["Name"])
	}
}

func TestPrintableDereferencesNestedPointers(t *testing.T) {
	id := 42
	name := "orm"
	value := 7
	model := printableTestModel{
		ID:     &id,
		Name:   &name,
		Values: []*int{&value, nil},
	}

	got, err := Printable(model)
	if err != nil {
		t.Fatalf("Printable() error = %v", err)
	}
	if want := `{"id":42,"name":"orm","values":[7,null]}`; got != want {
		t.Errorf("Printable() = %s; want %s", got, want)
	}
}

func TestToClass(t *testing.T) {
	model := &testModel{}
	result, err := ToClass(model, []byte(`{"Name":"orm","Count":3}`))
	if err != nil {
		t.Fatalf("ToClass() error = %v", err)
	}
	if result != model {
		t.Errorf("ToClass() returned a different model")
	}
}

func TestToClassInvalidJSON(t *testing.T) {
	model := &testModel{}
	if _, err := ToClass(model, []byte(`{"Name":`)); err == nil {
		t.Error("ToClass() should return an error for invalid JSON")
	}
}
