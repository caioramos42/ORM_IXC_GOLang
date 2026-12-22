package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const classeFinanceiraAnaliticaTable = "planejamento_analitico_finan"

type ClasseFinanceiraAnaliticaModel struct {
	Id                    *int    `json:"id"`
	IdPlanejamentoFinan   int     `json:"id_planejamento_finan"`
	PlanejamentoAnalitico string  `json:"planejamento_analitico"`
	Classificacao         *string `json:"classificacao"`
	Conta                 *string `json:"conta"`
	Tipo                  *string `json:"tipo"`
	Auxiliar              *string `json:"auxiliar"`
	Contador              *string `json:"contador"`
	TipoAux               *string `json:"tipo_aux"`
	PlanAux               *string `json:"plan_aux"`
}

type ClasseFinanceiraAnaliticaContext struct {
	*basetable.Context[ClasseFinanceiraAnaliticaModel]
	Id                    *mapper.Field[*int]
	IdPlanejamentoFinan   *mapper.Field[int]
	PlanejamentoAnalitico *mapper.Field[string]
	Classificacao         *mapper.Field[*string]
	Conta                 *mapper.Field[*string]
	Tipo                  *mapper.Field[*string]
	Auxiliar              *mapper.Field[*string]
	Contador              *mapper.Field[*string]
	TipoAux               *mapper.Field[*string]
	PlanAux               *mapper.Field[*string]
}

func NewClasseFinanceiraAnaliticaContext(manager interfaces.ISelectManager) (*ClasseFinanceiraAnaliticaContext, error) {
	model := &ClasseFinanceiraAnaliticaModel{}
	context := basetable.NewContext(classeFinanceiraAnaliticaTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append planejamento_analitico_finan fields: %w", err)
	}

	result := &ClasseFinanceiraAnaliticaContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize planejamento_analitico_finan fields: %w", err)
	}
	return result, nil
}
