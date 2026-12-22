package interfaces

import (
	"encoding/json"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type IRequestManager interface {
	MakeRequest(method enums.Actions, search *searchUtils.SearchModel) ([]json.RawMessage, error)
}
