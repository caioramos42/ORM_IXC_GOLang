package interfaces

import (
	"encoding/json"

	"orm_ixc_go/model/searchUtils"
)

type ISelectManager interface {
	Select(search *searchUtils.SearchModel) ([]json.RawMessage, error)
}
