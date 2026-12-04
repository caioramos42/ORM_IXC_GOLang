package mappers

import (
	"reflect"
	"testing"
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
