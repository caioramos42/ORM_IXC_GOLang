package basetable

import (
	"orm_ixc_go/interfaces"
	"orm_ixc_go/context/request"
)

type ModelWithoutID struct{}

func (m *ModelWithoutID) Error() string {
	return "O valor de id não foi definido"
}

type BaseTableModel struct {
	id    *int
	table string
	model interfaces.IContextModel
	manager request.Manager
}

func NewSetModel(context interfaces.IContextModel, manager request.Manager) *BaseTableModel {
	return &BaseTableModel{
		id:    nil,
		table: context.GetTable(),
		model: context,
		manager: manager,
	}
}

func (b *BaseTableModel) GetTable() string {
	return b.table
}

func (b *BaseTableModel) GetId() (int, error) {
	if b.id == nil {
		return -1, &ModelWithoutID{}
	}
	return *b.id, nil
}

func (b BaseTableModel) ToJson() ([]byte, error) {
	return b.model.ToJson()
}
