package contextmodels

import (
	"encoding/json"
	"testing"

	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
)

func TestMotivoDeInclusaoContextImplementsContextModel(t *testing.T) {
	ctx, err := NewMotivoDeInclusaoContext(request.NewManager("localhost", "token"))
	if err != nil {
		t.Fatalf("NewMotivoDeInclusaoContext() error = %v", err)
	}
	var _ interfaces.IContextModel = ctx
}

func TestMotivoDeInclusaoContextFieldsAndMetadata(t *testing.T) {
	ctx, err := NewMotivoDeInclusaoContext(request.NewManager("localhost", "token"))
	if err != nil {
		t.Fatalf("NewMotivoDeInclusaoContext() error = %v", err)
	}

	if got, want := ctx.GetTable(), motivoDeInclusaoTable; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}

	if got, want := ctx.Id.Name, "id"; got != want {
		t.Errorf("ID field name = %q; want %q", got, want)
	}
	if got, want := ctx.Id.GetType().String(), "int"; got != want {
		t.Errorf("ID field type = %q; want %q", got, want)
	}
	if got, want := ctx.Ativo.GetType().String(), "bool"; got != want {
		t.Errorf("Ativo field type = %q; want %q", got, want)
	}
	if got, want := ctx.Motivo.GetType().String(), "string"; got != want {
		t.Errorf("Motivo field type = %q; want %q", got, want)
	}

	fields := ctx.GetFields()
	if got, want := len(fields), 3; got != want {
		t.Fatalf("GetFields() returned %d fields; want %d", got, want)
	}
	for i, want := range []struct {
		name     string
		typeName string
	}{
		{name: "id", typeName: "int"},
		{name: "ativo", typeName: "bool"},
		{name: "motivo", typeName: "string"},
	} {
		if fields[i].Name != want.name {
			t.Errorf("field %d name = %q; want %q", i, fields[i].Name, want.name)
		}
		if got := fields[i].Type.String(); got != want.typeName {
			t.Errorf("field %q type = %q; want %q", fields[i].Name, got, want.typeName)
		}
	}
}

func TestMotivoDeInclusaoContextSerializesModelData(t *testing.T) {
	ctx, err := NewMotivoDeInclusaoContext(request.NewManager("localhost", "token"))
	if err != nil {
		t.Fatalf("NewMotivoDeInclusaoContext() error = %v", err)
	}
	*ctx.Get() = MotivoDeInclusao{
		ID:     7,
		Ativo:  true,
		Motivo: "Ajuste",
	}

	data, err := ctx.ToJson()
	if err != nil {
		t.Fatalf("ToJson() error = %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal(ToJson()) error = %v", err)
	}
	if got["id"] != float64(7) || got["ativo"] != true || got["motivo"] != "Ajuste" {
		t.Errorf("serialized model = %s; want id, ativo, and motivo values", data)
	}

	class, err := ctx.ToClass()
	if err != nil {
		t.Fatalf("ToClass() error = %v", err)
	}
	if class != ctx.Get() {
		t.Errorf("ToClass() = %v; want model pointer %v", class, ctx.Get())
	}
}
