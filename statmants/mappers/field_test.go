package mappers

import (
	"reflect"
	"testing"

	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

func TestGetField(t *testing.T) {
	field := Field[int]{Value: 5}
	got := field.Get()
	want := 5
	if got != want {
		t.Errorf("Field(2, 3) = %d; want %d", got, want)
	}
}

func TestGetType(t *testing.T) {
	field := Field[int]{Value: 5}
	got := field.GetType()
	want := reflect.TypeOf(0)
	if got != want {
		t.Errorf("Field(2, 3) = %v; want %v", got, want)
	}
}

func TestGetName(t *testing.T) {
	field := Field[int]{Value: 5}
	if got, want := field.GetName(10), "int"; got != want {
		t.Errorf("GetName() = %q; want %q", got, want)
	}
}

func TestDefinedFieldCreatesFieldWithStaticMetadata(t *testing.T) {
	definition := DefineField[int]("cliente.id")
	field := definition.New(5)

	if got, want := field.Name, "cliente.id"; got != want {
		t.Errorf("field name = %q; want %q", got, want)
	}
	if got, want := field.GetType(), reflect.TypeFor[int](); got != want {
		t.Errorf("field type = %v; want %v", got, want)
	}
	if got, want := field.Get(), 5; got != want {
		t.Errorf("field value = %d; want %d", got, want)
	}
}

func TestFieldOperatorsReturnSearchModels(t *testing.T) {
	field := NewField("cliente.id", 5)
	tests := []struct {
		name     string
		operator enums.Opers
	}{
		{name: "more than", operator: enums.MORETHAN},
		{name: "more than equals", operator: enums.MORETHANEQUALS},
		{name: "less than", operator: enums.LASTTHAN},
		{name: "less than equals", operator: enums.LASTTHANEQUALS},
		{name: "equals", operator: enums.EQUALS},
		{name: "different", operator: enums.DIFFERENT},
		{name: "like", operator: enums.LIKE},
		{name: "not like", operator: enums.NOTLIKE},
		{name: "in", operator: enums.IN},
		{name: "not in", operator: enums.NOTIN},
		{name: "between", operator: enums.BETWEEN},
		{name: "not between", operator: enums.NOTBETWEEN},
	}

	got := []*searchUtils.SearchModel{
		field.MoreThan(5),
		field.MoreThanEquals(5),
		field.LastThan(5),
		field.LastThanEqual(5),
		field.Equals(5),
		field.Different(5),
		field.Like(5),
		field.NotLike(5),
		field.In(5, 6),
		field.NotIn(5, 6),
		field.Between(5, 6),
		field.NotBetween(5, 6),
	}

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got[i].Oper != test.operator {
				t.Errorf("operator = %q; want %q", got[i].Oper, test.operator)
			}
			if got[i].SearchField != "cliente.id" {
				t.Errorf("search field = %q; want %q", got[i].SearchField, "cliente.id")
			}
		})
	}

	if got, want := got[8].Query, "5,6"; got != want {
		t.Errorf("In query = %q; want %q", got, want)
	}
	if got, want := got[10].Query, "5"; got != want {
		t.Errorf("Between query = %q; want %q", got, want)
	}
	if got, want := *got[10].SecondParameter, "6"; got != want {
		t.Errorf("Between second parameter = %q; want %q", got, want)
	}
	if got, want := *got[11].SecondParameter, "6"; got != want {
		t.Errorf("NotBetween second parameter = %q; want %q", got, want)
	}
}

func TestPointerFieldEqualsUsesPointedValue(t *testing.T) {
	value := 42
	field := NewField("radusuarios.id", &value)

	search := field.Equals(&value)
	if got, want := search.Query, "42"; got != want {
		t.Errorf("pointer field query = %q; want %q", got, want)
	}
}
