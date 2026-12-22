package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const planoDeVendaTable = "vd_contratos"

type PlanoDeVendaModel struct {
	Tipo                           string  `json:"tipo"`
	TipoPessoa                     string  `json:"tipo_pessoa"`
	Nome                           string  `json:"nome"`
	Id                             *int    `json:"id"`
	Descricao                      *string `json:"descricao"`
	Moeda                          *int    `json:"moeda"`
	IdTipoDocumento                *int    `json:"id_tipo_documento"`
	IdModelo                       *int    `json:"id_modelo"`
	IdCarteiraCobranca             *int    `json:"id_carteira_cobranca"`
	IdVendedor                     *int    `json:"id_vendedor"`
	IdFilial                       *int    `json:"id_filial"`
	Comissao                       *string `json:"comissao"`
	ValorContrato                  *string `json:"valor_contrato"`
	LimitarNLogins                 *string `json:"limitar_n_logins"`
	LoginsSimultaneos              *string `json:"logins_simultaneos"`
	Ativo                          *string `json:"Ativo"`
	BaseGeracaoPorTipoDoc          *string `json:"base_geracao_por_tipo_doc"`
	TipoDocOpc                     *int    `json:"tipo_doc_opc"`
	TipoDocOpc2                    *int    `json:"tipo_doc_opc2"`
	TipoDocOpc3                    *int    `json:"tipo_doc_opc3"`
	TipoDocOpc4                    *int    `json:"tipo_doc_opc4"`
	UltimaAtualizacao              *string `json:"ultima_atualizacao"`
	TelFranquiaSegundos            *string `json:"tel_franquia_segundos"`
	TelFranquiaPrefix              *string `json:"tel_franquia_prefix"`
	IdCidade                       *int    `json:"id_cidade"`
	IdTipoDocAtiv                  *int    `json:"id_tipo_doc_ativ"`
	IdProdutoAtiv                  *int    `json:"id_produto_ativ"`
	IdCondPagAtiv                  *int    `json:"id_cond_pag_ativ"`
	IdVendedorAtiv                 *int    `json:"id_vendedor_ativ"`
	Fidelidade                     *string `json:"fidelidade"`
	UtilizarDescontoAteVencimento  *string `json:"utilizar_desconto_ate_vencimento"`
	UtilizarDescontoPorRepeticao   *string `json:"utilizar_desconto_por_repeticao"`
	UtilizarDescontoNoProdutoPlano *string `json:"utilizar_desconto_no_produto_plano"`
	QtdeRepeticoesDesconto         *string `json:"qtde_repeticoes_desconto"`
	IdProdutoAteVencimento         *int    `json:"id_produto_ate_vencimento"`
	IdProdutoContratoVinc          *int    `json:"id_produto_contrato_vinc"`
	ValorDesconto                  *string `json:"valor_desconto"`
}

type PlanoDeVendaContext struct {
	*basetable.Context[PlanoDeVendaModel]
	Tipo                           *mapper.Field[string]
	TipoPessoa                     *mapper.Field[string]
	Nome                           *mapper.Field[string]
	Id                             *mapper.Field[*int]
	Descricao                      *mapper.Field[*string]
	Moeda                          *mapper.Field[*int]
	IdTipoDocumento                *mapper.Field[*int]
	IdModelo                       *mapper.Field[*int]
	IdCarteiraCobranca             *mapper.Field[*int]
	IdVendedor                     *mapper.Field[*int]
	IdFilial                       *mapper.Field[*int]
	Comissao                       *mapper.Field[*string]
	ValorContrato                  *mapper.Field[*string]
	LimitarNLogins                 *mapper.Field[*string]
	LoginsSimultaneos              *mapper.Field[*string]
	Ativo                          *mapper.Field[*string]
	BaseGeracaoPorTipoDoc          *mapper.Field[*string]
	TipoDocOpc                     *mapper.Field[*int]
	TipoDocOpc2                    *mapper.Field[*int]
	TipoDocOpc3                    *mapper.Field[*int]
	TipoDocOpc4                    *mapper.Field[*int]
	UltimaAtualizacao              *mapper.Field[*string]
	TelFranquiaSegundos            *mapper.Field[*string]
	TelFranquiaPrefix              *mapper.Field[*string]
	IdCidade                       *mapper.Field[*int]
	IdTipoDocAtiv                  *mapper.Field[*int]
	IdProdutoAtiv                  *mapper.Field[*int]
	IdCondPagAtiv                  *mapper.Field[*int]
	IdVendedorAtiv                 *mapper.Field[*int]
	Fidelidade                     *mapper.Field[*string]
	UtilizarDescontoAteVencimento  *mapper.Field[*string]
	UtilizarDescontoPorRepeticao   *mapper.Field[*string]
	UtilizarDescontoNoProdutoPlano *mapper.Field[*string]
	QtdeRepeticoesDesconto         *mapper.Field[*string]
	IdProdutoAteVencimento         *mapper.Field[*int]
	IdProdutoContratoVinc          *mapper.Field[*int]
	ValorDesconto                  *mapper.Field[*string]
}

func NewPlanoDeVendaContext(manager interfaces.ISelectManager) (*PlanoDeVendaContext, error) {
	model := &PlanoDeVendaModel{}
	context := basetable.NewContext(planoDeVendaTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append vd_contratos fields: %w", err)
	}

	result := &PlanoDeVendaContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize vd_contratos fields: %w", err)
	}
	return result, nil
}
