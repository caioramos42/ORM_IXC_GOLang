package main

import (
	"fmt"
	"strconv"
)

type Stringer interface {
	String() string
}

type StringField struct {
	Value string
}

func (s StringField) String() string {
	return s.Value
}

func ToString(any interface{}) string {
	v, ok := any.(Stringer)
	println("ok:", ok)
	println("v:", v)
	if v, ok := any.(Stringer); ok {
		return v.String()
	}
	switch v := any.(type) {
	case int:
		return strconv.Itoa(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case string:
		return v
	default:
		return ""
	}

}

type InvalidListLength struct{}

func (i *InvalidListLength) Error() string {
	return "O tamanho da lista deve ser maior ou igual a 2"
}

func reduce(f func(a int, b int) int, mylist []int) (int, error) {
	if len(mylist) < 2 {
		return 0, &InvalidListLength{}
	}

	final := f(mylist[0], mylist[1])
	for i := 2; i < len(mylist); i++ {
		final = f(final, mylist[i])
	}

	return final, nil
}

func xor(a int, b int) int {
	return a ^ b
}

func main() {
	val, err := reduce(xor, []int{1, 1, 2, 2, 3, 3, 3})
	if err != nil {
		fmt.Printf("%e\n", err)
	}
	fmt.Println(val)
}
