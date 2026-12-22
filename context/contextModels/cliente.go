package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const clienteTable = "cliente"

// ClienteModel contains the fields used by the table relationship example.
type ClienteModel struct {
	Id    int    `json:"id"`
	Razao string `json:"razao"`
}

type ClienteContext struct {
	*basetable.Context[ClienteModel]
	Id    *mapper.Field[int]
	Razao *mapper.Field[string]
}

func NewClienteContext(manager interfaces.ISelectManager) (*ClienteContext, error) {
	model := &ClienteModel{}
	context := basetable.NewContext(clienteTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append cliente fields: %w", err)
	}

	result := &ClienteContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize cliente fields: %w", err)
	}
	return result, nil
}
