package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const produtosTable = "produtos"

type ProdutosModel struct {
	Ativo                                          string  `json:"ativo"`
	Descricao                                      string  `json:"descricao"`
	Tipo                                           string  `json:"tipo"`
	ControlaEstoque                                string  `json:"controla_estoque"`
	Movimentacao                                   string  `json:"movimentacao"`
	IdSubGrupo                                     int     `json:"id_sub_grupo"`
	Unidade                                        int     `json:"unidade"`
	PrecoBase                                      string  `json:"preco_base"`
	AceitaValor                                    string  `json:"aceita_valor"`
	IcmsIssqn                                      string  `json:"icms_issqn"`
	Id                                             *int    `json:"id"`
	DescricaoAlt                                   *string `json:"descricao_alt"`
	DicaServicoControlaEstoque                     *string `json:"dica_servico_controla_estoque"`
	DicaPatrimonioControlaEstoque                  *string `json:"dica_patrimonio_controla_estoque"`
	SubgrupoTipo                                   *string `json:"subgrupo_tipo"`
	Valor                                          *string `json:"valor"`
	ValorCusto                                     *string `json:"valor_custo"`
	CustoMedio                                     *string `json:"custo_medio"`
	CustoMedioTotal                                *string `json:"custo_medio_total"`
	Obs                                            *string `json:"obs"`
	Saldo                                          *string `json:"saldo"`
	IdTabelaFipe                                   *int    `json:"id_tabela_fipe"`
	CodigoTecido                                   *string `json:"codigo_tecido"`
	QtdeMin                                        *string `json:"qtde_min"`
	QtdeMax                                        *string `json:"qtde_max"`
	VencimentoGarantia                             *string `json:"vencimento_garantia"`
	IdCategoriaPatrimonio                          *string `json:"id_categoria_patrimonio"`
	MargemLucro                                    *string `json:"margem_lucro"`
	Pcomissao                                      *string `json:"pcomissao"`
	Codigo                                         *string `json:"codigo"`
	CodigoBarras                                   *string `json:"codigo_barras"`
	UltimaAtualizacao                              *string `json:"ultima_atualizacao"`
	CodigoExternoProdutoCol                        *string `json:"codigo_externo_produto_col"`
	DescricaoProdutoCol                            *string `json:"descricao_produto_col"`
	TpTransacaoPry                                 *string `json:"tp_transacao_pry"`
	ExcecaoTributacaoNfcom                         *string `json:"excecao_tributacao_nfcom"`
	IdClassFiscal                                  *int    `json:"id_class_fiscal"`
	IdClassFiscalEntrada                           *int    `json:"id_class_fiscal_entrada"`
	Ncm                                            *int    `json:"ncm"`
	IdProdutosNcmCest                              *int    `json:"id_produtos_ncm_cest"`
	CodServico                                     *int    `json:"cod_servico"`
	CodClassificacaoServico                        *string `json:"cod_classificacao_servico"`
	CnpjOpLongaDistancia                           *string `json:"cnpj_op_longa_distancia"`
	IdentificacaoItemSped                          *string `json:"identificacao_item_sped"`
	IdContaEstoque                                 *int    `json:"id_conta_estoque"`
	IdContaDespesa                                 *int    `json:"id_conta_despesa"`
	IdContaReceita                                 *int    `json:"id_conta_receita"`
	IdContaComodato                                *int    `json:"id_conta_comodato"`
	CentroCustoRegraCriterio                       *string `json:"centro_custo_regra_criterio"`
	IdCentroCustoRelCentroCustoCategoriaPadrao     *int    `json:"id_centro_custo_rel_centro_custo_categoria_padrao"`
	IdCentroCustoCriterioRateio                    *int    `json:"id_centro_custo_criterio_rateio"`
	IdCentroResultadoRelCentroCustoCategoriaPadrao *int    `json:"id_centro_resultado_rel_centro_custo_categoria_padrao"`
	VICMSSTRet                                     *string `json:"vICMSSTRet"`
	IssNaturezaOperacao                            *string `json:"iss_natureza_operacao"`
	ControleImpressaoEtiqueta                      *string `json:"controle_impressao_etiqueta"`
	IdTipoDocumentoServico                         *int    `json:"id_tipo_documento_servico"`
	IdTipoDocumentoServicoPj                       *int    `json:"id_tipo_documento_servico_pj"`
	IdFrFaturamentoClassificacoes                  *int    `json:"id_fr_faturamento_classificacoes"`
	Imagem                                         *string `json:"imagem"`
	QtdeTecidoBase                                 *string `json:"qtde_tecido_base"`
	QtdeTecidoAlmofadas                            *string `json:"qtde_tecido_almofadas"`
	Pesob                                          *string `json:"pesob"`
	Pesol                                          *string `json:"pesol"`
	Altura                                         *string `json:"altura"`
	Largura                                        *string `json:"largura"`
	Profundidade                                   *string `json:"profundidade"`
	Ecommerce                                      *string `json:"ecommerce"`
	EcommercePgInicial                             *string `json:"ecommerce_pg_inicial"`
	MostraValorEcommerce                           *string `json:"mostra_valor_ecommerce"`
	TipoEcommerce                                  *string `json:"tipo_ecommerce"`
	EcommercePrioridade                            *string `json:"ecommerce_prioridade"`
	ValorPrefixo                                   *string `json:"valor_prefixo"`
	ValorSufixo                                    *string `json:"valor_sufixo"`
	DescricaoCompleta                              *string `json:"descricao_completa"`
	IdSvaIntegracao                                *int    `json:"id_sva_integracao"`
	IdSvaPacote                                    *string `json:"id_sva_pacote"`
	IdSvaPacoteAdicional                           *string `json:"id_sva_pacote_adicional"`
	Plataforma                                     *string `json:"plataforma"`
	TvIdPlataforma                                 *string `json:"tv_id_plataforma"`
	TvLineUp                                       *string `json:"tv_LineUp"`
	TvDataInicial                                  *string `json:"tv_data_inicial"`
	TvDataFinal                                    *string `json:"tv_data_final"`
	IdIntegracaoTv                                 *int    `json:"id_integracao_tv"`
	TvIdPacoteServicos                             *int    `json:"tv_id_pacote_servicos"`
	TvIdPacoteServicosWatch                        *string `json:"tv_id_pacote_servicos_watch"`
	DescricaoPacoteWatch                           *string `json:"descricao_pacote_watch"`
	TotalTicketsWatch                              *string `json:"total_tickets_watch"`
	TvIdPacotes                                    *string `json:"tv_id_pacotes"`
	TvIdPacoteTemporario                           *string `json:"tv_id_pacote_temporario"`
	TvDiasExpiracaoPacoteTemporario                *string `json:"tv_dias_expiracao_pacote_temporario"`
	TvMusProdutosDisponiveis                       *string `json:"tv_mus_produtos_disponiveis"`
	ProdutoPlayhub                                 *string `json:"produto_playhub"`
	TariffPlan                                     *string `json:"tariff_plan"`
	TvDtvgoProdutosDisponiveis                     *string `json:"tv_dtvgo_produtos_disponiveis"`
	TvIdPacotesAdicionais                          *string `json:"tv_id_pacotes_adicionais"`
	IdIntegracaoIot                                *int    `json:"id_integracao_iot"`
	IdProdutoIot                                   *string `json:"id_produto_iot"`
	TipoProdutoIntegracao                          *string `json:"tipo_produto_integracao"`
	IdAssinaturaIntegracao                         *int    `json:"id_assinatura_integracao"`
	PlataformaIntegracao                           *string `json:"plataforma_integracao"`
	Checkbox1                                      *string `json:"checkbox1"`
	Checkbox2                                      *string `json:"checkbox2"`
	Checkbox3                                      *string `json:"checkbox3"`
	Checkbox4                                      *string `json:"checkbox4"`
	Checkbox5                                      *string `json:"checkbox5"`
	Checkbox6                                      *string `json:"checkbox6"`
	Checkbox7                                      *string `json:"checkbox7"`
	Checkbox8                                      *string `json:"checkbox8"`
	Checkbox9                                      *string `json:"checkbox9"`
	Checkbox10                                     *string `json:"checkbox10"`
	Checkbox11                                     *string `json:"checkbox11"`
	Checkbox12                                     *string `json:"checkbox12"`
	Checkbox13                                     *string `json:"checkbox13"`
	Checkbox14                                     *string `json:"checkbox14"`
	Checkbox15                                     *string `json:"checkbox15"`
	Checkbox16                                     *string `json:"checkbox16"`
	Checkbox17                                     *string `json:"checkbox17"`
	Checkbox18                                     *string `json:"checkbox18"`
	Checkbox19                                     *string `json:"checkbox19"`
	Checkbox20                                     *string `json:"checkbox20"`
	Checkbox21                                     *string `json:"checkbox21"`
	Checkbox22                                     *string `json:"checkbox22"`
	Checkbox23                                     *string `json:"checkbox23"`
	Checkbox24                                     *string `json:"checkbox24"`
	Checkbox25                                     *string `json:"checkbox25"`
	Checkbox26                                     *string `json:"checkbox26"`
	Checkbox27                                     *string `json:"checkbox27"`
	Checkbox28                                     *string `json:"checkbox28"`
	Checkbox29                                     *string `json:"checkbox29"`
	Checkbox30                                     *string `json:"checkbox30"`
	Checkbox31                                     *string `json:"checkbox31"`
	Checkbox32                                     *string `json:"checkbox32"`
	Checkbox33                                     *string `json:"checkbox33"`
	Checkbox34                                     *string `json:"checkbox34"`
	Checkbox35                                     *string `json:"checkbox35"`
	Checkbox36                                     *string `json:"checkbox36"`
	Checkbox37                                     *string `json:"checkbox37"`
	Checkbox38                                     *string `json:"checkbox38"`
	Checkbox39                                     *string `json:"checkbox39"`
	Checkbox40                                     *string `json:"checkbox40"`
	Chassi                                         *string `json:"chassi"`
	Renavan                                        *string `json:"renavan"`
	Km                                             *string `json:"km"`
	VeiculoCor                                     *string `json:"veiculo_cor"`
	Cambio                                         *string `json:"cambio"`
	Qtdportas                                      *string `json:"qtdportas"`
	VeiculoCombustivel                             *string `json:"veiculo_combustivel"`
	Integrador                                     *int    `json:"integrador"`
	LimitePacote                                   *string `json:"limite_pacote"`
	ValorAdicionalPacote                           *string `json:"valor_adicional_pacote"`
}

type ProdutosContext struct {
	*basetable.Context[ProdutosModel]
	Ativo                                          *mapper.Field[string]
	Descricao                                      *mapper.Field[string]
	Tipo                                           *mapper.Field[string]
	ControlaEstoque                                *mapper.Field[string]
	Movimentacao                                   *mapper.Field[string]
	IdSubGrupo                                     *mapper.Field[int]
	Unidade                                        *mapper.Field[int]
	PrecoBase                                      *mapper.Field[string]
	AceitaValor                                    *mapper.Field[string]
	IcmsIssqn                                      *mapper.Field[string]
	Id                                             *mapper.Field[*int]
	DescricaoAlt                                   *mapper.Field[*string]
	DicaServicoControlaEstoque                     *mapper.Field[*string]
	DicaPatrimonioControlaEstoque                  *mapper.Field[*string]
	SubgrupoTipo                                   *mapper.Field[*string]
	Valor                                          *mapper.Field[*string]
	ValorCusto                                     *mapper.Field[*string]
	CustoMedio                                     *mapper.Field[*string]
	CustoMedioTotal                                *mapper.Field[*string]
	Obs                                            *mapper.Field[*string]
	Saldo                                          *mapper.Field[*string]
	IdTabelaFipe                                   *mapper.Field[*int]
	CodigoTecido                                   *mapper.Field[*string]
	QtdeMin                                        *mapper.Field[*string]
	QtdeMax                                        *mapper.Field[*string]
	VencimentoGarantia                             *mapper.Field[*string]
	IdCategoriaPatrimonio                          *mapper.Field[*string]
	MargemLucro                                    *mapper.Field[*string]
	Pcomissao                                      *mapper.Field[*string]
	Codigo                                         *mapper.Field[*string]
	CodigoBarras                                   *mapper.Field[*string]
	UltimaAtualizacao                              *mapper.Field[*string]
	CodigoExternoProdutoCol                        *mapper.Field[*string]
	DescricaoProdutoCol                            *mapper.Field[*string]
	TpTransacaoPry                                 *mapper.Field[*string]
	ExcecaoTributacaoNfcom                         *mapper.Field[*string]
	IdClassFiscal                                  *mapper.Field[*int]
	IdClassFiscalEntrada                           *mapper.Field[*int]
	Ncm                                            *mapper.Field[*int]
	IdProdutosNcmCest                              *mapper.Field[*int]
	CodServico                                     *mapper.Field[*int]
	CodClassificacaoServico                        *mapper.Field[*string]
	CnpjOpLongaDistancia                           *mapper.Field[*string]
	IdentificacaoItemSped                          *mapper.Field[*string]
	IdContaEstoque                                 *mapper.Field[*int]
	IdContaDespesa                                 *mapper.Field[*int]
	IdContaReceita                                 *mapper.Field[*int]
	IdContaComodato                                *mapper.Field[*int]
	CentroCustoRegraCriterio                       *mapper.Field[*string]
	IdCentroCustoRelCentroCustoCategoriaPadrao     *mapper.Field[*int]
	IdCentroCustoCriterioRateio                    *mapper.Field[*int]
	IdCentroResultadoRelCentroCustoCategoriaPadrao *mapper.Field[*int]
	VICMSSTRet                                     *mapper.Field[*string]
	IssNaturezaOperacao                            *mapper.Field[*string]
	ControleImpressaoEtiqueta                      *mapper.Field[*string]
	IdTipoDocumentoServico                         *mapper.Field[*int]
	IdTipoDocumentoServicoPj                       *mapper.Field[*int]
	IdFrFaturamentoClassificacoes                  *mapper.Field[*int]
	Imagem                                         *mapper.Field[*string]
	QtdeTecidoBase                                 *mapper.Field[*string]
	QtdeTecidoAlmofadas                            *mapper.Field[*string]
	Pesob                                          *mapper.Field[*string]
	Pesol                                          *mapper.Field[*string]
	Altura                                         *mapper.Field[*string]
	Largura                                        *mapper.Field[*string]
	Profundidade                                   *mapper.Field[*string]
	Ecommerce                                      *mapper.Field[*string]
	EcommercePgInicial                             *mapper.Field[*string]
	MostraValorEcommerce                           *mapper.Field[*string]
	TipoEcommerce                                  *mapper.Field[*string]
	EcommercePrioridade                            *mapper.Field[*string]
	ValorPrefixo                                   *mapper.Field[*string]
	ValorSufixo                                    *mapper.Field[*string]
	DescricaoCompleta                              *mapper.Field[*string]
	IdSvaIntegracao                                *mapper.Field[*int]
	IdSvaPacote                                    *mapper.Field[*string]
	IdSvaPacoteAdicional                           *mapper.Field[*string]
	Plataforma                                     *mapper.Field[*string]
	TvIdPlataforma                                 *mapper.Field[*string]
	TvLineUp                                       *mapper.Field[*string]
	TvDataInicial                                  *mapper.Field[*string]
	TvDataFinal                                    *mapper.Field[*string]
	IdIntegracaoTv                                 *mapper.Field[*int]
	TvIdPacoteServicos                             *mapper.Field[*int]
	TvIdPacoteServicosWatch                        *mapper.Field[*string]
	DescricaoPacoteWatch                           *mapper.Field[*string]
	TotalTicketsWatch                              *mapper.Field[*string]
	TvIdPacotes                                    *mapper.Field[*string]
	TvIdPacoteTemporario                           *mapper.Field[*string]
	TvDiasExpiracaoPacoteTemporario                *mapper.Field[*string]
	TvMusProdutosDisponiveis                       *mapper.Field[*string]
	ProdutoPlayhub                                 *mapper.Field[*string]
	TariffPlan                                     *mapper.Field[*string]
	TvDtvgoProdutosDisponiveis                     *mapper.Field[*string]
	TvIdPacotesAdicionais                          *mapper.Field[*string]
	IdIntegracaoIot                                *mapper.Field[*int]
	IdProdutoIot                                   *mapper.Field[*string]
	TipoProdutoIntegracao                          *mapper.Field[*string]
	IdAssinaturaIntegracao                         *mapper.Field[*int]
	PlataformaIntegracao                           *mapper.Field[*string]
	Checkbox1                                      *mapper.Field[*string]
	Checkbox2                                      *mapper.Field[*string]
	Checkbox3                                      *mapper.Field[*string]
	Checkbox4                                      *mapper.Field[*string]
	Checkbox5                                      *mapper.Field[*string]
	Checkbox6                                      *mapper.Field[*string]
	Checkbox7                                      *mapper.Field[*string]
	Checkbox8                                      *mapper.Field[*string]
	Checkbox9                                      *mapper.Field[*string]
	Checkbox10                                     *mapper.Field[*string]
	Checkbox11                                     *mapper.Field[*string]
	Checkbox12                                     *mapper.Field[*string]
	Checkbox13                                     *mapper.Field[*string]
	Checkbox14                                     *mapper.Field[*string]
	Checkbox15                                     *mapper.Field[*string]
	Checkbox16                                     *mapper.Field[*string]
	Checkbox17                                     *mapper.Field[*string]
	Checkbox18                                     *mapper.Field[*string]
	Checkbox19                                     *mapper.Field[*string]
	Checkbox20                                     *mapper.Field[*string]
	Checkbox21                                     *mapper.Field[*string]
	Checkbox22                                     *mapper.Field[*string]
	Checkbox23                                     *mapper.Field[*string]
	Checkbox24                                     *mapper.Field[*string]
	Checkbox25                                     *mapper.Field[*string]
	Checkbox26                                     *mapper.Field[*string]
	Checkbox27                                     *mapper.Field[*string]
	Checkbox28                                     *mapper.Field[*string]
	Checkbox29                                     *mapper.Field[*string]
	Checkbox30                                     *mapper.Field[*string]
	Checkbox31                                     *mapper.Field[*string]
	Checkbox32                                     *mapper.Field[*string]
	Checkbox33                                     *mapper.Field[*string]
	Checkbox34                                     *mapper.Field[*string]
	Checkbox35                                     *mapper.Field[*string]
	Checkbox36                                     *mapper.Field[*string]
	Checkbox37                                     *mapper.Field[*string]
	Checkbox38                                     *mapper.Field[*string]
	Checkbox39                                     *mapper.Field[*string]
	Checkbox40                                     *mapper.Field[*string]
	Chassi                                         *mapper.Field[*string]
	Renavan                                        *mapper.Field[*string]
	Km                                             *mapper.Field[*string]
	VeiculoCor                                     *mapper.Field[*string]
	Cambio                                         *mapper.Field[*string]
	Qtdportas                                      *mapper.Field[*string]
	VeiculoCombustivel                             *mapper.Field[*string]
	Integrador                                     *mapper.Field[*int]
	LimitePacote                                   *mapper.Field[*string]
	ValorAdicionalPacote                           *mapper.Field[*string]
}

func NewProdutosContext(manager interfaces.ISelectManager) (*ProdutosContext, error) {
	model := &ProdutosModel{}
	context := basetable.NewContext(produtosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append produtos fields: %w", err)
	}

	result := &ProdutosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize produtos fields: %w", err)
	}
	return result, nil
}
