package contextmodels

import(
	"orm_ixc_go/interfaces"
)

type motivoDeInclusaoContext struct{
	model interfaces.ITableModel
}

func (m *motivoDeInclusaoContext) Select(){}
func (m *motivoDeInclusaoContext) Insert(){}
func (m *motivoDeInclusaoContext) Update(){}
func (m *motivoDeInclusaoContext) Delete(){}

func NewMotivoDeInclusaoContext(){}
