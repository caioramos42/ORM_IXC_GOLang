package interfaces

import (
	"net/http"
	"orm_ixc_go/enums"
)

type IManager interface {
	InsertTable(model ITableModel)
	InsertID(model ITableModel) error
	InsertBody(model ITableModel) error
	MakeRequest(method enums.Actions, model ITableModel) (*http.Request, error)
}
