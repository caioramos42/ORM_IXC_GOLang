package searchUtils

import (
	"encoding/json"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"strings"
	"testing"
)

func TestBuildGridParameters(t *testing.T) {
	grid := NewGridParam(
		"field",
		enums.EQUALS,
		"query",
		enums.AND,
		nil,
	)
	gridOutput := grid.ToString()
	t.Log(gridOutput)
}

func TestGridParamToJson(t *testing.T) {
	second := "20"
	grid := NewGridParam("cliente.id", enums.BETWEEN, "10", enums.AND, &second)

	data, err := grid.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["TB"] != "cliente.id" {
		t.Errorf("TB = %v; want cliente.id", got["TB"])
	}
	if got["OP"] != "BE" {
		t.Errorf("OP = %v; want BE", got["OP"])
	}
	if got["C"] != "AND" {
		t.Errorf("C = %v; want AND", got["C"])
	}
	if got["P"] != "10" {
		t.Errorf("P = %v; want 10", got["P"])
	}
	if got["P2"] != "20" {
		t.Errorf("P2 = %v; want 20", got["P2"])
	}
}

func TestGridParamToJsonOmitsSecondParameter(t *testing.T) {
	grid := NewGridParam("cliente.id", enums.EQUALS, "1", enums.OR, nil)
	data, err := grid.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}
	if strings.Contains(string(data), "P2") {
		t.Errorf("ToJson() should omit P2: %s", data)
	}
}
