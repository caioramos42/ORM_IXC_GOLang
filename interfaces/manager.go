package interfaces

import (
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"net/http"
)

type IManager interface {
	InsertTable(model ITableModel)
	InsertID(model ITableModel) error
	InsertBody(model ITableModel) error
	MakeRequest(method enums.Actions, model ITableModel) (*http.Request, error)
}
