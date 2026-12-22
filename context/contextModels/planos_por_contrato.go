package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const planosPorContratoTable = "vd_contratos_produtos"

type PlanosPorContratoModel struct {
	Tipo                          string  `json:"tipo"`
	Qtde                          string  `json:"qtde"`
	ValorUnit                     string  `json:"valor_unit"`
	FixarIp                       string  `json:"fixar_ip"`
	Id                            *int    `json:"id"`
	IdProduto                     *int    `json:"id_produto"`
	IdPlano                       *int    `json:"id_plano"`
	Descricao                     *string `json:"descricao"`
	Obs                           *string `json:"obs"`
	ValorAteVencimento            *string `json:"valor_ate_vencimento"`
	TipoDesconto                  *string `json:"tipo_desconto"`
	Repetir                       *string `json:"repetir"`
	QtdeRepeticoesDescontoProduto *string `json:"qtde_repeticoes_desconto_produto"`
	ValorDescontoProduto          *string `json:"valor_desconto_produto"`
	DescontoPercentual            *string `json:"desconto_percentual"`
	UltimaAtualizacao             *string `json:"ultima_atualizacao"`
	DescricaoPlanoValor1          *string `json:"descricao_plano_valor_1"`
	DescricaoPlanoValor2          *string `json:"descricao_plano_valor_2"`
	IdTipoDocumento               *int    `json:"id_tipo_documento"`
	IdContrato                    *string `json:"id_contrato"`
	IdVdContrato                  *string `json:"id_vd_contrato"`
	LimitePacote                  *string `json:"limite_pacote"`
	ValorAdicionalPacote          *string `json:"valor_adicional_pacote"`
}

type PlanosPorContratoContext struct {
	*basetable.Context[PlanosPorContratoModel]
	Tipo                          *mapper.Field[string]
	Qtde                          *mapper.Field[string]
	ValorUnit                     *mapper.Field[string]
	FixarIp                       *mapper.Field[string]
	Id                            *mapper.Field[*int]
	IdProduto                     *mapper.Field[*int]
	IdPlano                       *mapper.Field[*int]
	Descricao                     *mapper.Field[*string]
	Obs                           *mapper.Field[*string]
	ValorAteVencimento            *mapper.Field[*string]
	TipoDesconto                  *mapper.Field[*string]
	Repetir                       *mapper.Field[*string]
	QtdeRepeticoesDescontoProduto *mapper.Field[*string]
	ValorDescontoProduto          *mapper.Field[*string]
	DescontoPercentual            *mapper.Field[*string]
	UltimaAtualizacao             *mapper.Field[*string]
	DescricaoPlanoValor1          *mapper.Field[*string]
	DescricaoPlanoValor2          *mapper.Field[*string]
	IdTipoDocumento               *mapper.Field[*int]
	IdContrato                    *mapper.Field[*string]
	IdVdContrato                  *mapper.Field[*string]
	LimitePacote                  *mapper.Field[*string]
	ValorAdicionalPacote          *mapper.Field[*string]
}

func NewPlanosPorContratoContext(manager interfaces.ISelectManager) (*PlanosPorContratoContext, error) {
	model := &PlanosPorContratoModel{}
	context := basetable.NewContext(planosPorContratoTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append vd_contratos_produtos fields: %w", err)
	}

	result := &PlanosPorContratoContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize vd_contratos_produtos fields: %w", err)
	}
	return result, nil
}
