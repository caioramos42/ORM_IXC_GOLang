package tablemodels

import (
	decorator "orm_ixc_go/decorators"
	"orm_ixc_go/interfaces"
	"orm_ixc_go/model/basetable"
	mapper "orm_ixc_go/statmants/mappers"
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
