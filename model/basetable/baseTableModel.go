package basetable

import (
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
)

type ModelWithoutID struct{}

func (m *ModelWithoutID) Error() string {
	return "O valor de id não foi definido"
}

type BaseTableModel struct {
	id      *int
	table   string
	model   interfaces.IContextModel
	manager interfaces.IManager
}

func NewSetModel(context interfaces.IContextModel, manager interfaces.IManager) *BaseTableModel {
	return &BaseTableModel{
		id:      nil,
		table:   context.GetTable(),
		model:   context,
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
