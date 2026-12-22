package tablemodels

import (
	"testing"

	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
)

func newMotivoDeInclusaoModel() *basetable.BaseTableModel {
	return MotivoInclusaoModel(request.NewManager("localhost", "token"))
}

func TestMotivoDeInclusaoGetTable(t *testing.T) {
	model := newMotivoDeInclusaoModel()
	if got, want := model.GetTable(), "cliente_contrato_motivo_inclusao"; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}
}

func TestMotivoDeInclusaoToJson(t *testing.T) {
	model := newMotivoDeInclusaoModel()
	data, err := model.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}
	if len(data) == 0 {
		t.Error("ToJson() returned empty JSON")
	}
}

func TestMotivoDeInclusaoGetIdBeforeSet(t *testing.T) {
	model := newMotivoDeInclusaoModel()
	if _, err := model.GetId(); err == nil {
		t.Fatal("GetId() should return an error when the ID is unset")
	}
}
