package interfaces

type IContextModel interface {
	GetTable() string
	ToDict() ([]byte, error)
	ToClass() (interface{}, error)
}