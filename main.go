package main

import (
	"strconv"
)

type Stringer interface{
	String() string
}

type StringField struct{
	Value string
}

func (s StringField) String() string{
	return s.Value
}


func ToString(any interface{}) string{
	v, ok := any.(Stringer)
	println("ok:", ok)
	println("v:", v)
	if v, ok := any.(Stringer); ok{
		return v.String()
	}
	switch v := any.(type){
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

func main(){
	f := StringField{Value: "flamengo"}
	println(ToString(f))
}