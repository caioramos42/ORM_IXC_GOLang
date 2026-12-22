package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const rastreadoresDeVeiculosTable = "veiculos_tracker"

type RastreadoresDeVeiculosModel struct {
	Rastreador string  `json:"rastreador"`
	Lastupdate string  `json:"lastupdate"`
	Id         *int    `json:"id"`
	Speed      *string `json:"speed"`
	Latitude   *string `json:"latitude"`
	Longitude  *string `json:"longitude"`
	GpsTime    *string `json:"gps_time"`
}

type RastreadoresDeVeiculosContext struct {
	*basetable.Context[RastreadoresDeVeiculosModel]
	Rastreador *mapper.Field[string]
	Lastupdate *mapper.Field[string]
	Id         *mapper.Field[*int]
	Speed      *mapper.Field[*string]
	Latitude   *mapper.Field[*string]
	Longitude  *mapper.Field[*string]
	GpsTime    *mapper.Field[*string]
}

func NewRastreadoresDeVeiculosContext(manager interfaces.ISelectManager) (*RastreadoresDeVeiculosContext, error) {
	model := &RastreadoresDeVeiculosModel{}
	context := basetable.NewContext(rastreadoresDeVeiculosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append veiculos_tracker fields: %w", err)
	}

	result := &RastreadoresDeVeiculosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize veiculos_tracker fields: %w", err)
	}
	return result, nil
}
