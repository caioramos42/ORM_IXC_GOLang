package tablemodels

import "testing"

func TestMotivoDeInclusaoGetTable(t *testing.T) {
	model := MotivoInclusaoModel()
	if got, want := model.GetTable(), "cliente_contrato_motivo_inclusao"; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}
}

func TestMotivoDeInclusaoToJson(t *testing.T) {
	model := MotivoInclusaoModel()
	data, err := model.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}
	if len(data) == 0 {
		t.Error("ToJson() returned empty JSON")
	}
}

func TestMotivoDeInclusaoToClass(t *testing.T) {
	model := MotivoInclusaoModel()
	got, err := model.ToClass()
	if err != nil {
		t.Fatalf("ToClass() error = %v", err)
	}
	if got != model {
		t.Error("ToClass() returned a different model")
	}
}
