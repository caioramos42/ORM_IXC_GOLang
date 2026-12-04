package basetable

import "orm_ixc_go/interfaces"

type ModelWithoutID struct{}

func (m *ModelWithoutID) Error() string{
	return "O valor de id não foi definido"
}

type BaseTableModel struct {
	id		*int
	table	string
	model	interfaces.IContextModel
}

func (b *BaseTableModel) GetTable() string{
	return b.GetTable()
}

func (b *BaseTableModel) GetId() (int, error){
	if b.id == nil{
		return -1, &ModelWithoutID{} 
	}
	return *b.id, nil
}

func (b BaseTableModel) ToJson() ([]byte, error){
	return b.model.ToJson()
}