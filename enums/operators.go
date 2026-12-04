package enums

type Opers string

const (
	MORETHAN       Opers = ">"
	MORETHANEQUALS Opers = ">="
	LASTTHAN       Opers = "<"
	LASTTHANEQUALS Opers = "<="
	EQUALS         Opers = "="
	LIKE           Opers = "L"
	IN             Opers = "IN"
	DIFFERENT      Opers = "!="
	NOTLIKE        Opers = "NL"
	NOTIN          Opers = "NI"
	BETWEEN        Opers = "BE"
	NOTBETWEEN     Opers = "NBE"
)

func (o Opers) String() string {
	return string(o)
}

type LogicOpers string

const (
	AND LogicOpers = "AND"
	OR  LogicOpers = "OR"
)

func (l LogicOpers) String() string {
	return string(l)
}
