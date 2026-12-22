package contextmodels

import (
	"testing"

	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
)

func TestNewRadUsuariosContextInitializesFullSchema(t *testing.T) {
	ctx, err := NewRadUsuariosContext(request.NewManager("localhost", "token"))
	if err != nil {
		t.Fatalf("NewRadUsuariosContext() error = %v", err)
	}

	if got, want := ctx.GetTable(), radUsuariosTable; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}
	if got, want := len(ctx.GetFields()), 132; got != want {
		t.Errorf("GetFields() returned %d fields; want %d", got, want)
	}
	if got, want := ctx.Id.Name, "id"; got != want {
		t.Errorf("ID field name = %q; want %q", got, want)
	}
	if got, want := ctx.Id.GetType().String(), "*int"; got != want {
		t.Errorf("ID field type = %q; want %q", got, want)
	}
	if got, want := ctx.Login.Name, "login"; got != want {
		t.Errorf("Login field name = %q; want %q", got, want)
	}
	if got, want := ctx.Login.GetType().String(), "string"; got != want {
		t.Errorf("Login field type = %q; want %q", got, want)
	}
}

func TestNewClienteFibraContextInitializesFullSchema(t *testing.T) {
	ctx, err := NewClienteFibraContext(request.NewManager("localhost", "token"))
	if err != nil {
		t.Fatalf("NewClienteFibraContext() error = %v", err)
	}

	if got, want := ctx.GetTable(), clienteFibraTable; got != want {
		t.Errorf("GetTable() = %q; want %q", got, want)
	}
	if got, want := len(ctx.GetFields()), 74; got != want {
		t.Errorf("GetFields() returned %d fields; want %d", got, want)
	}
	if got, want := ctx.RadpopEstrutura.Name, "radpop_estrutura"; got != want {
		t.Errorf("RadpopEstrutura field name = %q; want %q", got, want)
	}
	if got, want := ctx.TipoOperacao.GetType().String(), "*string"; got != want {
		t.Errorf("TipoOperacao field type = %q; want %q", got, want)
	}
}
