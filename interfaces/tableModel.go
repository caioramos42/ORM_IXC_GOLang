package interfaces

type ITableModel interface {
	GetTable() string
	GetId() (int, error)
	ToJson() ([]byte, error)
}
