package interfaces

import (
	"encoding/json"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type ISelectManager interface {
	Select(search *searchUtils.SearchModel) ([]json.RawMessage, error)
}
