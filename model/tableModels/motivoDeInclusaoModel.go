package tablemodels

import (
	decorator "orm_ixc_go/decorators"
	mapper "orm_ixc_go/statmants/mappers"
)

type motivoDeInclusaoModel struct {
	tableName string
	id        *mapper.Field[int]
	ativo     *mapper.Field[bool]
	motivo    *mapper.Field[string]
}

func newMotivoDeInclusaoModel() *motivoDeInclusaoModel {
	return &motivoDeInclusaoModel{
		tableName: "cliente_contrato_motivo_inclusao",
		id:        nil,
		ativo:     nil,
		motivo:    nil,
	}
}
func (m *motivoDeInclusaoModel) GetTable() string {
	return m.tableName
}
func (m *motivoDeInclusaoModel) ToDict() ([]byte, error) {
	return decorator.ToJSON(m)
}
func (m *motivoDeInclusaoModel) ToClass() (interface{}, error) {
	return m, nil
}
