package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const motivoDeInclusaoTable = "cliente_contrato_motivo_inclusao"

type MotivoDeInclusao struct {
	ID     int    `json:"id"`
	Ativo  bool   `json:"ativo"`
	Motivo string `json:"motivo"`
}

type MotivoDeInclusaoContext struct {
	*basetable.Context[MotivoDeInclusao]
	Id     *mapper.Field[int]
	Ativo  *mapper.Field[bool]
	Motivo *mapper.Field[string]
}

func NewMotivoDeInclusaoContext(manager interfaces.ISelectManager) (*MotivoDeInclusaoContext, error) {
	model := &MotivoDeInclusao{}
	context := basetable.NewContext(
		motivoDeInclusaoTable,
		model,
		manager,
	)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append motivo de inclusão fields: %w", err)
	}

	result := &MotivoDeInclusaoContext{
		Context: context,
	}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize motivo de inclusão fields: %w", err)
	}

	return result, nil
}
