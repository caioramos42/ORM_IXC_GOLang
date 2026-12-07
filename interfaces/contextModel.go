package interfaces

type IContextModel interface {
	GetTable() string
	ToJson() ([]byte, error)
	ToClass() (interface{}, error)
	Printable(value any) (string, error)
}
