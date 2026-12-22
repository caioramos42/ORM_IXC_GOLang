package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const contaContabilSinteticaTable = "planejamento_analitico"

type ContaContabilSinteticaModel struct {
	Id              *int    `json:"id"`
	Tipo            string  `json:"tipo"`
	Planejamento    string  `json:"planejamento"`
	NivelSuperior   *int    `json:"nivel_superior"`
	Subtipo         *string `json:"subtipo"`
	CodPlanejamento *string `json:"cod_planejamento"`
	ContaDominio    *string `json:"conta_dominio"`
	Contador        *string `json:"contador"`
	PlanAux         *string `json:"plan_aux"`
	TipoAux         *string `json:"tipo_aux"`
}

type ContaContabilSinteticaContext struct {
	*basetable.Context[ContaContabilSinteticaModel]
	Id              *mapper.Field[*int]
	Tipo            *mapper.Field[string]
	Planejamento    *mapper.Field[string]
	NivelSuperior   *mapper.Field[*int]
	Subtipo         *mapper.Field[*string]
	CodPlanejamento *mapper.Field[*string]
	ContaDominio    *mapper.Field[*string]
	Contador        *mapper.Field[*string]
	PlanAux         *mapper.Field[*string]
	TipoAux         *mapper.Field[*string]
}

func NewContaContabilSinteticaContext(manager interfaces.ISelectManager) (*ContaContabilSinteticaContext, error) {
	model := &ContaContabilSinteticaModel{}
	context := basetable.NewContext(contaContabilSinteticaTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append planejamento_analitico fields: %w", err)
	}

	result := &ContaContabilSinteticaContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize planejamento_analitico fields: %w", err)
	}
	return result, nil
}
