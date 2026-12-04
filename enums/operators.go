package enums

type Opers string


const(
    MORETHAN = ">"
    MORETHANEQUALS = ">="
    LASTTHAN = "<"
    LASTTHANEQUALS = "<="
    EQUALS = "="
    LIKE = "L"
    IN = "IN"
    DIFFERENT = "!="
    NOTLIKE = "NL"
    NOTIN = "NI"
    BETWEEN = "BE"
    NOTBETWEEN = "NBE"
)

type LogicOpers string

const(
    AND = "AND"
    OR = "OR"
)