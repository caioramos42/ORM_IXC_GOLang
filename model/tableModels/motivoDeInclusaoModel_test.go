package tablemodels

import "testing"

func TestMotivoDeInclusaoGetTable(t *testing.T) {
	model := newMotivoDeInclusaoModel()
	if got, want := model.GetTable(), "cliente_contrato_motivo_inclusao"; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}
}

func TestMotivoDeInclusaoToDict(t *testing.T) {
	model := newMotivoDeInclusaoModel()
	data, err := model.ToDict()
	if err != nil {
		t.Fatalf("ToDict() error = %v", err)
	}
	if len(data) == 0 {
		t.Error("ToDict() returned empty JSON")
	}
}

func TestMotivoDeInclusaoToClass(t *testing.T) {
	model := newMotivoDeInclusaoModel()
	got, err := model.ToClass()
	if err != nil {
		t.Fatalf("ToClass() error = %v", err)
	}
	if got != model {
		t.Error("ToClass() returned a different model")
	}
}
