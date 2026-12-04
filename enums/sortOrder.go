package enums

type Order string

const (
	ASC  Order = "asc"
	DESC Order = "desc"
)

func (o Order) String() string {
	return string(o)
}
