package interfaces

import (
	"encoding/json"

	"orm_ixc_go/enums"
	"orm_ixc_go/model/searchUtils"
)

type IRequestManager interface {
	MakeRequest(method enums.Actions, search *searchUtils.SearchModel) ([]json.RawMessage, error)
}
