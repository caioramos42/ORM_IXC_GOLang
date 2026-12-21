package enums

type BooleanEnum string

const(
	SIM BooleanEnum = "S"
	NAO BooleanEnum = "N"
)

func (b BooleanEnum) String() string{
	return string(b)
}