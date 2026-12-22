package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const tipoDocumentoTable = "tipo_documento"

type TipoDocumentoModel struct {
	Codigo                          string  `json:"codigo"`
	TipoDocumento                   string  `json:"tipo_documento"`
	Tipo                            string  `json:"tipo"`
	GeraFinan                       string  `json:"gera_finan"`
	GeraContab                      string  `json:"gera_contab"`
	GeraFiscal                      string  `json:"gera_fiscal"`
	GeraEstoque                     string  `json:"gera_estoque"`
	RegimeTributario                string  `json:"regime_tributario"`
	NfImportacao                    string  `json:"nf_importacao"`
	MaskEntradaQuantidade           string  `json:"mask_entrada_quantidade"`
	MaskEntradaValorUnit            string  `json:"mask_entrada_valor_unit"`
	TipoRateioFrete                 string  `json:"tipo_rateio_frete"`
	MaskSaidaQuantidade             string  `json:"mask_saida_quantidade"`
	MaskSaidaValorUnit              string  `json:"mask_saida_valor_unit"`
	GeraServicos                    string  `json:"gera_servicos"`
	FinanceiroLiberado              string  `json:"financeiro_liberado"`
	DicaAjustaPatrimonio            string  `json:"dica_ajusta_patrimonio"`
	DicaImpostoRetido               string  `json:"dica_imposto_retido"`
	Id                              *int    `json:"id"`
	ModeloImpressaoNota             *int    `json:"modelo_impressao_nota"`
	EnderecoPadraoAlert             *string `json:"endereco_padrao_alert"`
	IdFilial                        *int    `json:"id_filial"`
	UltimaAtualizacao               *string `json:"ultima_atualizacao"`
	IsentoIvaCol                    *string `json:"isento_iva_col"`
	TipoTributacao                  *string `json:"tipo_tributacao"`
	ModeloNf                        *string `json:"modelo_nf"`
	SerieNf                         *string `json:"serie_nf"`
	FinalidadeNfeTipoDoc            *string `json:"finalidade_nfe_tipo_doc"`
	TpNotaDebito                    *string `json:"tp_nota_debito"`
	TpNotaCredito                   *string `json:"tp_nota_credito"`
	NaturezaDentroEstado            *int    `json:"natureza_dentro_estado"`
	NaturezaForaEstado              *int    `json:"natureza_fora_estado"`
	IndPres                         *string `json:"indPres"`
	ExibirTributosCsllIrrf          *string `json:"exibir_tributos_csll_irrf"`
	Impostometro                    *string `json:"impostometro"`
	DescricaoProdutoNf              *string `json:"descricao_produto_nf"`
	DescProdArqFiscais              *string `json:"desc_prod_arq_fiscais"`
	GerarProdutosValorZerado        *string `json:"gerar_produtos_valor_zerado"`
	ConverterTributacaoEntradaXml   *string `json:"converter_tributacao_entrada_xml"`
	SomaFreteBaseCalc               *string `json:"soma_frete_base_calc"`
	SomaVoutrosBaseCalc             *string `json:"soma_voutros_base_calc"`
	SomaFreteBaseCalcPisCofins      *string `json:"soma_frete_base_calc_pis_cofins"`
	SomaVoutrosBaseCalcPisCofins    *string `json:"soma_voutros_base_calc_pis_cofins"`
	NatBcCred                       *string `json:"nat_bc_cred"`
	GeraServicosNf                  *string `json:"gera_servicos_nf"`
	GeraInternet                    *string `json:"gera_internet"`
	GeraMercadoria                  *string `json:"gera_mercadoria"`
	GeraTelefonia                   *string `json:"gera_telefonia"`
	GeraSva                         *string `json:"gera_sva"`
	GeraSmp                         *string `json:"gera_smp"`
	GeraTv                          *string `json:"gera_tv"`
	GeraFcemSped                    *string `json:"gera_fcem_sped"`
	AlterarDescricaoNf              *string `json:"alterar_descricao_nf"`
	NaturezaOperacao                *string `json:"natureza_operacao"`
	NfComplementarTpDoc             *string `json:"nf_complementar_tp_doc"`
	NfComplementarComodatoSaida     *string `json:"nf_complementar_comodato_saida"`
	NfComplementarComodatoEntrada   *string `json:"nf_complementar_comodato_entrada"`
	DicaNotaComplementarComodatoMov *string `json:"dica_nota_complementar_comodato_mov"`
	ModeloImpressaoNotaCol          *string `json:"modelo_impressao_nota_col"`
	DescricaoModeloImpressao        *string `json:"descricao_modelo_impressao"`
	NumeroAutomaticoFaturaSiigoCol  *string `json:"numero_automatico_fatura_siigo_col"`
	AtualizaCustoMedio              *string `json:"atualiza_custo_medio"`
	EmiteNfeEntrada                 *string `json:"emite_nfe_entrada"`
	IdAlmoxPadrao                   *int    `json:"id_almox_padrao"`
	ControleEstoque                 *string `json:"controle_estoque"`
	AjustaPatrimonio                *string `json:"ajusta_patrimonio"`
	IrDescontaPisRetidoTotal        *string `json:"ir_desconta_pis_retido_total"`
	IrDescontaCofinsRetidoTotal     *string `json:"ir_desconta_cofins_retido_total"`
	IrDescontaCsllRetidoTotal       *string `json:"ir_desconta_csll_retido_total"`
	IrDescontaIrrfRetidoTotal       *string `json:"ir_desconta_irrf_retido_total"`
	IrDescontaInssRetidoTotal       *string `json:"ir_desconta_inss_retido_total"`
	IrDescontaIssRetidoTotal        *string `json:"ir_desconta_iss_retido_total"`
	CstPisTipoDoc                   *string `json:"cst_pis_tipo_doc"`
	AliquotaPisTipoDoc              *string `json:"aliquota_pis_tipo_doc"`
	CstCofinsTipoDoc                *string `json:"cst_cofins_tipo_doc"`
	AliquotaCofinsTipoDoc           *string `json:"aliquota_cofins_tipo_doc"`
	IdCnfGradeCtb                   *int    `json:"id_cnf_grade_ctb"`
	IdCnfGradeCtbCancelamento       *int    `json:"id_cnf_grade_ctb_cancelamento"`
	RegimeContabilizacao            *string `json:"regime_contabilizacao"`
	CodigoClassificacaoSped         *string `json:"codigo_classificacao_sped"`
	TipoReceitaSped                 *string `json:"tipo_receita_sped"`
	GrupoTensaoEnergia              *string `json:"grupo_tensao_energia"`
	TipoLigacaoEnergia              *string `json:"tipo_ligacao_energia"`
	CodigoConsumoEnergia            *string `json:"codigo_consumo_energia"`
}

type TipoDocumentoContext struct {
	*basetable.Context[TipoDocumentoModel]
	Codigo                          *mapper.Field[string]
	TipoDocumento                   *mapper.Field[string]
	Tipo                            *mapper.Field[string]
	GeraFinan                       *mapper.Field[string]
	GeraContab                      *mapper.Field[string]
	GeraFiscal                      *mapper.Field[string]
	GeraEstoque                     *mapper.Field[string]
	RegimeTributario                *mapper.Field[string]
	NfImportacao                    *mapper.Field[string]
	MaskEntradaQuantidade           *mapper.Field[string]
	MaskEntradaValorUnit            *mapper.Field[string]
	TipoRateioFrete                 *mapper.Field[string]
	MaskSaidaQuantidade             *mapper.Field[string]
	MaskSaidaValorUnit              *mapper.Field[string]
	GeraServicos                    *mapper.Field[string]
	FinanceiroLiberado              *mapper.Field[string]
	DicaAjustaPatrimonio            *mapper.Field[string]
	DicaImpostoRetido               *mapper.Field[string]
	Id                              *mapper.Field[*int]
	ModeloImpressaoNota             *mapper.Field[*int]
	EnderecoPadraoAlert             *mapper.Field[*string]
	IdFilial                        *mapper.Field[*int]
	UltimaAtualizacao               *mapper.Field[*string]
	IsentoIvaCol                    *mapper.Field[*string]
	TipoTributacao                  *mapper.Field[*string]
	ModeloNf                        *mapper.Field[*string]
	SerieNf                         *mapper.Field[*string]
	FinalidadeNfeTipoDoc            *mapper.Field[*string]
	TpNotaDebito                    *mapper.Field[*string]
	TpNotaCredito                   *mapper.Field[*string]
	NaturezaDentroEstado            *mapper.Field[*int]
	NaturezaForaEstado              *mapper.Field[*int]
	IndPres                         *mapper.Field[*string]
	ExibirTributosCsllIrrf          *mapper.Field[*string]
	Impostometro                    *mapper.Field[*string]
	DescricaoProdutoNf              *mapper.Field[*string]
	DescProdArqFiscais              *mapper.Field[*string]
	GerarProdutosValorZerado        *mapper.Field[*string]
	ConverterTributacaoEntradaXml   *mapper.Field[*string]
	SomaFreteBaseCalc               *mapper.Field[*string]
	SomaVoutrosBaseCalc             *mapper.Field[*string]
	SomaFreteBaseCalcPisCofins      *mapper.Field[*string]
	SomaVoutrosBaseCalcPisCofins    *mapper.Field[*string]
	NatBcCred                       *mapper.Field[*string]
	GeraServicosNf                  *mapper.Field[*string]
	GeraInternet                    *mapper.Field[*string]
	GeraMercadoria                  *mapper.Field[*string]
	GeraTelefonia                   *mapper.Field[*string]
	GeraSva                         *mapper.Field[*string]
	GeraSmp                         *mapper.Field[*string]
	GeraTv                          *mapper.Field[*string]
	GeraFcemSped                    *mapper.Field[*string]
	AlterarDescricaoNf              *mapper.Field[*string]
	NaturezaOperacao                *mapper.Field[*string]
	NfComplementarTpDoc             *mapper.Field[*string]
	NfComplementarComodatoSaida     *mapper.Field[*string]
	NfComplementarComodatoEntrada   *mapper.Field[*string]
	DicaNotaComplementarComodatoMov *mapper.Field[*string]
	ModeloImpressaoNotaCol          *mapper.Field[*string]
	DescricaoModeloImpressao        *mapper.Field[*string]
	NumeroAutomaticoFaturaSiigoCol  *mapper.Field[*string]
	AtualizaCustoMedio              *mapper.Field[*string]
	EmiteNfeEntrada                 *mapper.Field[*string]
	IdAlmoxPadrao                   *mapper.Field[*int]
	ControleEstoque                 *mapper.Field[*string]
	AjustaPatrimonio                *mapper.Field[*string]
	IrDescontaPisRetidoTotal        *mapper.Field[*string]
	IrDescontaCofinsRetidoTotal     *mapper.Field[*string]
	IrDescontaCsllRetidoTotal       *mapper.Field[*string]
	IrDescontaIrrfRetidoTotal       *mapper.Field[*string]
	IrDescontaInssRetidoTotal       *mapper.Field[*string]
	IrDescontaIssRetidoTotal        *mapper.Field[*string]
	CstPisTipoDoc                   *mapper.Field[*string]
	AliquotaPisTipoDoc              *mapper.Field[*string]
	CstCofinsTipoDoc                *mapper.Field[*string]
	AliquotaCofinsTipoDoc           *mapper.Field[*string]
	IdCnfGradeCtb                   *mapper.Field[*int]
	IdCnfGradeCtbCancelamento       *mapper.Field[*int]
	RegimeContabilizacao            *mapper.Field[*string]
	CodigoClassificacaoSped         *mapper.Field[*string]
	TipoReceitaSped                 *mapper.Field[*string]
	GrupoTensaoEnergia              *mapper.Field[*string]
	TipoLigacaoEnergia              *mapper.Field[*string]
	CodigoConsumoEnergia            *mapper.Field[*string]
}

func NewTipoDocumentoContext(manager interfaces.ISelectManager) (*TipoDocumentoContext, error) {
	model := &TipoDocumentoModel{}
	context := basetable.NewContext(tipoDocumentoTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append tipo_documento fields: %w", err)
	}

	result := &TipoDocumentoContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize tipo_documento fields: %w", err)
	}
	return result, nil
}
