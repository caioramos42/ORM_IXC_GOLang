package tablemodels

import (
	decorator "github.com/caioramos42/ORM_IXC_GOLang/decorators"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

type motivoDeInclusaoModel struct {
	tableName string
	id        *mapper.Field[int]
	ativo     *mapper.Field[bool]
	motivo    *mapper.Field[string]
}

func MotivoInclusaoModel(manager interfaces.IManager) *basetable.BaseTableModel {
	return basetable.NewSetModel(
		&motivoDeInclusaoModel{
			tableName: "cliente_contrato_motivo_inclusao",
			id:        nil,
			ativo:     nil,
			motivo:    nil,
		},
		manager,
	)
}
func (m *motivoDeInclusaoModel) GetTable() string {
	return m.tableName
}
func (m *motivoDeInclusaoModel) ToJson() ([]byte, error) {
	return decorator.ToJSON(m)
}
func (m *motivoDeInclusaoModel) ToClass() (interface{}, error) {
	return m, nil
}

func (m *motivoDeInclusaoModel) Printable(value any) (string, error) {
	return decorator.Printable(value)
}
