package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const movimentoDeProdutosTable = "movimento_produtos"

type MovimentoDeProdutosModel struct {
	IdProduto                       int     `json:"id_produto"`
	IdUnidade                       int     `json:"id_unidade"`
	IdAlmox                         int     `json:"id_almox"`
	Quantidade                      string  `json:"quantidade"`
	ValorUnitario                   string  `json:"valor_unitario"`
	ValorTotal                      string  `json:"valor_total"`
	Estoque                         string  `json:"estoque"`
	Tipo                            string  `json:"tipo"`
	UnidadeSigla                    string  `json:"unidade_sigla"`
	DicaOutrasDespesas              string  `json:"dica_outras_despesas"`
	Id                              *int    `json:"id"`
	TipoPreenchimentoTributacao     *string `json:"tipo_preenchimento_tributacao"`
	CodigoFornecedor                *int    `json:"codigo_fornecedor"`
	DescricaoFornecedor             *string `json:"descricao_fornecedor"`
	Descricao                       *string `json:"descricao"`
	LabelProdutoPratrimonial        *string `json:"label_produto_pratrimonial"`
	GarantiaAte                     *string `json:"garantia_ate"`
	FieldsetUtilizaFatorConversao   *string `json:"fieldset_utiliza_fator_conversao"`
	LabelInfoQtdeProdutoPatrimonial *string `json:"label_info_qtde_produto_patrimonial"`
	Pdesconto                       *string `json:"pdesconto"`
	ValorFrete                      *string `json:"valor_frete"`
	Vdesconto                       *string `json:"vdesconto"`
	IdItensPedido                   *string `json:"id_itens_pedido"`
	IdEntrada                       *string `json:"id_entrada"`
	IdPedidoCompra                  *string `json:"id_pedido_compra"`
	IdPedidoCompraItens             *string `json:"id_pedido_compra_itens"`
	QtdeSaida                       *string `json:"qtde_saida"`
	IdInventario                    *string `json:"id_inventario"`
	Data                            *string `json:"data"`
	FilialId                        *string `json:"filial_id"`
	FatorConversao                  *string `json:"fator_conversao"`
	IdNegociacao                    *string `json:"id_negociacao"`
	TipoProduto                     *string `json:"tipo_produto"`
	IdTransfAlmoxItem               *string `json:"id_transf_almox_item"`
	IdMoeda                         *string `json:"id_moeda"`
	IdEstrutura                     *string `json:"id_estrutura"`
	Imobilizado                     *string `json:"imobilizado"`
	EhImportacaoXml                 *string `json:"eh_importacao_xml"`
	UltimaAtualizacao               *string `json:"ultima_atualizacao"`
	IdSaida                         *string `json:"id_saida"`
	OrigemMovimento                 *string `json:"origem_movimento"`
	Mac                             *string `json:"mac"`
	NumeroSerie                     *string `json:"numero_serie"`
	TributacaoDigitada              *string `json:"tributacao_digitada"`
	IdClassFiscal                   *int    `json:"id_class_fiscal"`
	Cfop                            *int    `json:"cfop"`
	Ncm                             *int    `json:"ncm"`
	IcmsSnStributaria               *string `json:"icms_sn_stributaria"`
	ValorIcm                        *string `json:"valor_icm"`
	ValorFcp                        *string `json:"valor_fcp"`
	ValorIpi                        *string `json:"valor_ipi"`
	IssValor                        *string `json:"iss_valor"`
	ValorIcmsSt                     *string `json:"valor_icms_st"`
	ValorFcpSt                      *string `json:"valor_fcp_st"`
	ValorOutros                     *string `json:"valor_outros"`
	PisRetidoValor                  *string `json:"pis_retido_valor"`
	CofinsRetidoValor               *string `json:"cofins_retido_valor"`
	CsllValor                       *string `json:"csll_valor"`
	IrrfValor                       *string `json:"irrf_valor"`
	InssValor                       *string `json:"inss_valor"`
	IssValorRetido                  *string `json:"iss_valor_retido"`
	FormaTributacao                 *string `json:"forma_tributacao"`
	CodClassificacaoTributCbsIbs    *string `json:"cod_classificacao_tribut_cbs_ibs"`
	CodSituacaoTributCbsIbs         *string `json:"cod_situacao_tribut_cbs_ibs"`
	CbsIbsBaseCalculo               *string `json:"cbs_ibs_base_calculo"`
	ReducaoAliquota                 *string `json:"reducao_aliquota"`
	CbsAliquota                     *string `json:"cbs_aliquota"`
	AliquotaCbsEfetiva              *string `json:"aliquota_cbs_efetiva"`
	CbsValor                        *string `json:"cbs_valor"`
	IbsEstadualAliquota             *string `json:"ibs_estadual_aliquota"`
	AliquotaIbsEfetiva              *string `json:"aliquota_ibs_efetiva"`
	IbsEstadualValor                *string `json:"ibs_estadual_valor"`
	IbsMunicipalAliquota            *string `json:"ibs_municipal_aliquota"`
	AliquotaIbsEfetivaMunic         *string `json:"aliquota_ibs_efetiva_munic"`
	IbsMunicipalValor               *string `json:"ibs_municipal_valor"`
	ValorIbs                        *string `json:"valor_ibs"`
	Html                            *string `json:"html"`
}

type MovimentoDeProdutosContext struct {
	*basetable.Context[MovimentoDeProdutosModel]
	IdProduto                       *mapper.Field[int]
	IdUnidade                       *mapper.Field[int]
	IdAlmox                         *mapper.Field[int]
	Quantidade                      *mapper.Field[string]
	ValorUnitario                   *mapper.Field[string]
	ValorTotal                      *mapper.Field[string]
	Estoque                         *mapper.Field[string]
	Tipo                            *mapper.Field[string]
	UnidadeSigla                    *mapper.Field[string]
	DicaOutrasDespesas              *mapper.Field[string]
	Id                              *mapper.Field[*int]
	TipoPreenchimentoTributacao     *mapper.Field[*string]
	CodigoFornecedor                *mapper.Field[*int]
	DescricaoFornecedor             *mapper.Field[*string]
	Descricao                       *mapper.Field[*string]
	LabelProdutoPratrimonial        *mapper.Field[*string]
	GarantiaAte                     *mapper.Field[*string]
	FieldsetUtilizaFatorConversao   *mapper.Field[*string]
	LabelInfoQtdeProdutoPatrimonial *mapper.Field[*string]
	Pdesconto                       *mapper.Field[*string]
	ValorFrete                      *mapper.Field[*string]
	Vdesconto                       *mapper.Field[*string]
	IdItensPedido                   *mapper.Field[*string]
	IdEntrada                       *mapper.Field[*string]
	IdPedidoCompra                  *mapper.Field[*string]
	IdPedidoCompraItens             *mapper.Field[*string]
	QtdeSaida                       *mapper.Field[*string]
	IdInventario                    *mapper.Field[*string]
	Data                            *mapper.Field[*string]
	FilialId                        *mapper.Field[*string]
	FatorConversao                  *mapper.Field[*string]
	IdNegociacao                    *mapper.Field[*string]
	TipoProduto                     *mapper.Field[*string]
	IdTransfAlmoxItem               *mapper.Field[*string]
	IdMoeda                         *mapper.Field[*string]
	IdEstrutura                     *mapper.Field[*string]
	Imobilizado                     *mapper.Field[*string]
	EhImportacaoXml                 *mapper.Field[*string]
	UltimaAtualizacao               *mapper.Field[*string]
	IdSaida                         *mapper.Field[*string]
	OrigemMovimento                 *mapper.Field[*string]
	Mac                             *mapper.Field[*string]
	NumeroSerie                     *mapper.Field[*string]
	TributacaoDigitada              *mapper.Field[*string]
	IdClassFiscal                   *mapper.Field[*int]
	Cfop                            *mapper.Field[*int]
	Ncm                             *mapper.Field[*int]
	IcmsSnStributaria               *mapper.Field[*string]
	ValorIcm                        *mapper.Field[*string]
	ValorFcp                        *mapper.Field[*string]
	ValorIpi                        *mapper.Field[*string]
	IssValor                        *mapper.Field[*string]
	ValorIcmsSt                     *mapper.Field[*string]
	ValorFcpSt                      *mapper.Field[*string]
	ValorOutros                     *mapper.Field[*string]
	PisRetidoValor                  *mapper.Field[*string]
	CofinsRetidoValor               *mapper.Field[*string]
	CsllValor                       *mapper.Field[*string]
	IrrfValor                       *mapper.Field[*string]
	InssValor                       *mapper.Field[*string]
	IssValorRetido                  *mapper.Field[*string]
	FormaTributacao                 *mapper.Field[*string]
	CodClassificacaoTributCbsIbs    *mapper.Field[*string]
	CodSituacaoTributCbsIbs         *mapper.Field[*string]
	CbsIbsBaseCalculo               *mapper.Field[*string]
	ReducaoAliquota                 *mapper.Field[*string]
	CbsAliquota                     *mapper.Field[*string]
	AliquotaCbsEfetiva              *mapper.Field[*string]
	CbsValor                        *mapper.Field[*string]
	IbsEstadualAliquota             *mapper.Field[*string]
	AliquotaIbsEfetiva              *mapper.Field[*string]
	IbsEstadualValor                *mapper.Field[*string]
	IbsMunicipalAliquota            *mapper.Field[*string]
	AliquotaIbsEfetivaMunic         *mapper.Field[*string]
	IbsMunicipalValor               *mapper.Field[*string]
	ValorIbs                        *mapper.Field[*string]
	Html                            *mapper.Field[*string]
}

func NewMovimentoDeProdutosContext(manager interfaces.ISelectManager) (*MovimentoDeProdutosContext, error) {
	model := &MovimentoDeProdutosModel{}
	context := basetable.NewContext(movimentoDeProdutosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append movimento_produtos fields: %w", err)
	}

	result := &MovimentoDeProdutosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize movimento_produtos fields: %w", err)
	}
	return result, nil
}
