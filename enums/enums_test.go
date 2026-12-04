package enums

import "testing"

func TestOrderString(t *testing.T) {
	if got, want := ASC.String(), "asc"; got != want {
		t.Errorf("ASC.String() = %q; want %q", got, want)
	}
	if got, want := DESC.String(), "desc"; got != want {
		t.Errorf("DESC.String() = %q; want %q", got, want)
	}
}

func TestOperatorAndLogicOperatorString(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "more than", got: MORETHAN.String(), want: ">"},
		{name: "equals", got: EQUALS.String(), want: "="},
		{name: "between", got: BETWEEN.String(), want: "BE"},
		{name: "and", got: AND.String(), want: "AND"},
		{name: "or", got: OR.String(), want: "OR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("String() = %q; want %q", tt.got, tt.want)
			}
		})
	}
}
