package utils

import "testing"

type testStringer struct {
	value string
}

func (s testStringer) ToString() string {
	return s.value
}

func TestToString(t *testing.T) {
	tests := []struct {
		name string
		in   interface{}
		want string
	}{
		{name: "stringer", in: testStringer{value: "custom"}, want: "custom"},
		{name: "integer", in: 42, want: "42"},
		{name: "unsigned integer", in: uint16(7), want: "7"},
		{name: "float32", in: float32(1.5), want: "1.50"},
		{name: "float64", in: 2.25, want: "2.25"},
		{name: "string", in: "text", want: "text"},
		{name: "integer pointer", in: intPointer(42), want: "42"},
		{name: "nil integer pointer", in: (*int)(nil), want: "<nil>"},
		{name: "default", in: []int{1, 2}, want: "[1 2]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToString(tt.in); got != tt.want {
				t.Errorf("ToString(%v) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func intPointer(value int) *int {
	return &value
}
