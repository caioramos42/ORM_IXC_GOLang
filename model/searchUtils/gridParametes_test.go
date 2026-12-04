package searchUtils

import (
	//"fmt"
	"orm_ixc_go/enums"
	"testing"
)

func TestBuildGridParameters(t *testing.T){
	grid := NewGridParam(
		"field",
		enums.Opers("EQUALS"),
		"query",
		enums.LogicOpers("AND"),
		nil,
	)
	gridOutput := grid.ToString()
	t.Log(gridOutput)
}