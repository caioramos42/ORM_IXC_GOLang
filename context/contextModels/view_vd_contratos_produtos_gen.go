package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const viewVdContratosProdutosGenTable = "view_vd_contratos_produtos_gen"

type ViewVdContratosProdutosGenModel struct {
	Id                 *int    `json:"id"`
	Qtde               *string `json:"qtde"`
	IdContrato         *string `json:"id_contrato"`
	IdVdContrato       *string `json:"id_vd_contrato"`
	ClienteContratoId  *string `json:"cliente_contrato_id"`
	IdPlano            *int    `json:"id_plano"`
	IdUnidade          *int    `json:"id_unidade"`
	LoginsSimultaneos  *string `json:"logins_simultaneos"`
	Tipo               *string `json:"tipo"`
	TipoProdutosPlano  *string `json:"tipo_produtos_plano"`
	ValorUnit          *string `json:"valor_unit"`
	ValorBruto         *string `json:"valor_bruto"`
	ValorDesconto      *string `json:"valor_desconto"`
	ValorLiquido       *string `json:"valor_liquido"`
	Descricao          *string `json:"descricao"`
	IdProduto          *int    `json:"id_produto"`
	Obs                *string `json:"obs"`
	ValorAteVencimento *string `json:"valor_ate_vencimento"`
	ValorAcrescimo     *string `json:"valor_acrescimo"`
	IdTipoDocumento    *string `json:"id_tipo_documento"`
}

type ViewVdContratosProdutosGenContext struct {
	*basetable.Context[ViewVdContratosProdutosGenModel]
	Id                 *mapper.Field[*int]
	Qtde               *mapper.Field[*string]
	IdContrato         *mapper.Field[*string]
	IdVdContrato       *mapper.Field[*string]
	ClienteContratoId  *mapper.Field[*string]
	IdPlano            *mapper.Field[*int]
	IdUnidade          *mapper.Field[*int]
	LoginsSimultaneos  *mapper.Field[*string]
	Tipo               *mapper.Field[*string]
	TipoProdutosPlano  *mapper.Field[*string]
	ValorUnit          *mapper.Field[*string]
	ValorBruto         *mapper.Field[*string]
	ValorDesconto      *mapper.Field[*string]
	ValorLiquido       *mapper.Field[*string]
	Descricao          *mapper.Field[*string]
	IdProduto          *mapper.Field[*int]
	Obs                *mapper.Field[*string]
	ValorAteVencimento *mapper.Field[*string]
	ValorAcrescimo     *mapper.Field[*string]
	IdTipoDocumento    *mapper.Field[*string]
}

func NewViewVdContratosProdutosGenContext(manager interfaces.ISelectManager) (*ViewVdContratosProdutosGenContext, error) {
	model := &ViewVdContratosProdutosGenModel{}
	context := basetable.NewContext(viewVdContratosProdutosGenTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append view_vd_contratos_produtos_gen fields: %w", err)
	}

	result := &ViewVdContratosProdutosGenContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize view_vd_contratos_produtos_gen fields: %w", err)
	}
	return result, nil
}
