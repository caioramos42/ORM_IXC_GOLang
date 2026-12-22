package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const aReceberTable = "fn_areceber"

type ContasAReceberModel struct {
	Id                                 *int    `json:"id"`
	IdCliente                          int     `json:"id_cliente"`
	IdConta                            int     `json:"id_conta"`
	FilialId                           int     `json:"filial_id"`
	DataEmissao                        string  `json:"data_emissao"`
	DataVencimento                     string  `json:"data_vencimento"`
	Valor                              string  `json:"valor"`
	TipoRecebimento                    string  `json:"tipo_recebimento"`
	IdContaClassFinanA                 *int    `json:"id_conta_class_finan_a"`
	AgenciaSequencial                  *string `json:"agencia_sequencial"`
	Documento                          *string `json:"documento"`
	Previsao                           string  `json:"previsao"`
	IdCarteiraCobranca                 *int    `json:"id_carteira_cobranca"`
	Obs                                *string `json:"obs"`
	DataInicial                        *string `json:"data_inicial"`
	DataFinal                          *string `json:"data_final"`
	Status                             *string `json:"status"`
	IdSaida                            *string `json:"id_saida"`
	Liberado                           *string `json:"liberado"`
	NnBoleto                           *string `json:"nn_boleto"`
	GatewayLink                        *string `json:"gateway_link"`
	GerencianetToken                   *string `json:"gerencianet_token"`
	TipoConta                          *string `json:"tipo_conta"`
	IdCobranca                         *string `json:"id_cobranca"`
	StatusCobranca                     *string `json:"status_cobranca"`
	IdNotaGerada                       *string `json:"id_nota_gerada"`
	IdImImovel                         *string `json:"id_im_imovel"`
	Impresso                           *string `json:"impresso"`
	ArquivoRemessaBaixado              *string `json:"arquivo_remessa_baixado"`
	Duplicata                          *string `json:"duplicata"`
	IdSip                              *string `json:"id_sip"`
	TipoRenegociacao                   *string `json:"tipo_renegociacao"`
	IdRenegociacao                     *string `json:"id_renegociacao"`
	IdRenegociacaoNovo                 *string `json:"id_renegociacao_novo"`
	Boleto                             *string `json:"boleto"`
	FormaRecebimento                   *string `json:"forma_recebimento"`
	CreditoData                        *string `json:"credito_data"`
	BaixaData                          *string `json:"baixa_data"`
	BaixaIdOperador                    *string `json:"baixa_id_operador"`
	CancelamentoIdOperador             *string `json:"cancelamento_id_operador"`
	NumeroParcelaRecorrente            *string `json:"numero_parcela_recorrente"`
	Nparcela                           *string `json:"nparcela"`
	IdContratoPrincipal                *string `json:"id_contrato_principal"`
	PrevisaoContaReceita               *string `json:"previsao_conta_receita"`
	TipoCobranca                       *string `json:"tipo_cobranca"`
	ParcelaProporcional                *string `json:"parcela_proporcional"`
	TipoPagamentoCartao                *string `json:"tipo_pagamento_cartao"`
	TituloProtestado                   *string `json:"titulo_protestado"`
	DescontoCondicionalValor           *string `json:"desconto_condicional_valor"`
	ValidadeDescontoCondicional        *string `json:"validade_desconto_condicional"`
	IdNotaGeradaOpc2                   *string `json:"id_nota_gerada_opc2"`
	IdNotaGeradaOpc3                   *string `json:"id_nota_gerada_opc3"`
	IdNotaGeradaOpc4                   *string `json:"id_nota_gerada_opc4"`
	IdLoteGeracaoFinanceiroFatura      *string `json:"id_lote_geracao_financeiro_fatura"`
	TituloRenegociado                  *string `json:"titulo_renegociado"`
	IdCobrancaRegua                    *string `json:"id_cobranca_regua"`
	IdLoteCobrancaRegua                *string `json:"id_lote_cobranca_regua"`
	EtapaEnvioRegua                    *string `json:"etapa_envio_regua"`
	StatusCobrancaRegua                *string `json:"status_cobranca_regua"`
	IdsContratosOrigem                 *string `json:"ids_contratos_origem"`
	EmCobranca                         *string `json:"em_cobranca"`
	ValorAberto                        *string `json:"valor_aberto"`
	ValorRecebido                      *string `json:"valor_recebido"`
	PagamentoValor                     *string `json:"pagamento_valor"`
	ValorJuros                         *string `json:"valor_juros"`
	ValorMultas                        *string `json:"valor_multas"`
	PagamentoData                      *string `json:"pagamento_data"`
	ValorCancelado                     *string `json:"valor_cancelado"`
	DataCancelamento                   *string `json:"data_cancelamento"`
	OrigemImportacao                   *string `json:"origem_importacao"`
	TituloImportado                    *string `json:"titulo_importado"`
	AguardandoConfirmacaoPagamento     *string `json:"aguardando_confirmacao_pagamento"`
	ParceladoCartao                    *string `json:"parcelado_cartao"`
	BandeiraPagamento                  *string `json:"bandeira_pagamento"`
	RecebidoViaPix                     *string `json:"recebido_via_pix"`
	RecebidoPorRecorrencia             *string `json:"recebido_por_recorrencia"`
	Estornado                          *string `json:"estornado"`
	ContaRecebimento                   *int    `json:"conta_recebimento"`
	IdRemessa                          *string `json:"id_remessa"`
	LinhaDigitavel                     *string `json:"linha_digitavel"`
	IdRemessaAlteracao                 *string `json:"id_remessa_alteracao"`
	MotivoAlteracao                    *string `json:"motivo_alteracao"`
	PixTxid                            *string `json:"pix_txid"`
	TipoCobrancaPix                    *string `json:"tipo_cobranca_pix"`
	PixTxidRecorrente                  *string `json:"pix_txid_recorrente"`
	PixStatusRecorrente                *string `json:"pix_status_recorrente"`
	TentativaPixRecorrente             *string `json:"tentativa_pix_recorrente"`
	DataPrevistaTentativaPixRecorrente *string `json:"data_prevista_tentativa_pix_recorrente"`
	LiberaPeriodo                      *string `json:"libera_periodo"`
	IdMotCancelamento                  *int    `json:"id_mot_cancelamento"`
	IdContrato                         *int    `json:"id_contrato"`
	IdContratoAvulso                   *int    `json:"id_contrato_avulso"`
	UltimaAtualizacao                  *string `json:"ultima_atualizacao"`
	BotoesClasseFinan                  *string `json:"botoes_classe_finan"`
	IdContaClassFinan                  *int    `json:"id_conta_class_finan"`
	ValorClassFinan                    *string `json:"valor_class_finan"`
	GridClasseFinan                    *string `json:"grid_classe_finan"`
	JsonClassFinan                     *string `json:"json_class_finan"`
	IdNfGerada                         *int    `json:"id_nf_gerada"`
	IdNfOpcional2                      *int    `json:"id_nf_opcional2"`
	IdNfOpcional3                      *int    `json:"id_nf_opcional3"`
	IdNfOpcional4                      *int    `json:"id_nf_opcional4"`
}

type AReceberContext struct {
	*basetable.Context[ContasAReceberModel]
	Id                                 *mapper.Field[*int]
	IdCliente                          *mapper.Field[int]
	IdConta                            *mapper.Field[int]
	FilialId                           *mapper.Field[int]
	DataEmissao                        *mapper.Field[string]
	DataVencimento                     *mapper.Field[string]
	Valor                              *mapper.Field[string]
	TipoRecebimento                    *mapper.Field[string]
	IdContaClassFinanA                 *mapper.Field[*int]
	AgenciaSequencial                  *mapper.Field[*string]
	Documento                          *mapper.Field[*string]
	Previsao                           *mapper.Field[string]
	IdCarteiraCobranca                 *mapper.Field[*int]
	Obs                                *mapper.Field[*string]
	DataInicial                        *mapper.Field[*string]
	DataFinal                          *mapper.Field[*string]
	Status                             *mapper.Field[*string]
	IdSaida                            *mapper.Field[*string]
	Liberado                           *mapper.Field[*string]
	NnBoleto                           *mapper.Field[*string]
	GatewayLink                        *mapper.Field[*string]
	GerencianetToken                   *mapper.Field[*string]
	TipoConta                          *mapper.Field[*string]
	IdCobranca                         *mapper.Field[*string]
	StatusCobranca                     *mapper.Field[*string]
	IdNotaGerada                       *mapper.Field[*string]
	IdImImovel                         *mapper.Field[*string]
	Impresso                           *mapper.Field[*string]
	ArquivoRemessaBaixado              *mapper.Field[*string]
	Duplicata                          *mapper.Field[*string]
	IdSip                              *mapper.Field[*string]
	TipoRenegociacao                   *mapper.Field[*string]
	IdRenegociacao                     *mapper.Field[*string]
	IdRenegociacaoNovo                 *mapper.Field[*string]
	Boleto                             *mapper.Field[*string]
	FormaRecebimento                   *mapper.Field[*string]
	CreditoData                        *mapper.Field[*string]
	BaixaData                          *mapper.Field[*string]
	BaixaIdOperador                    *mapper.Field[*string]
	CancelamentoIdOperador             *mapper.Field[*string]
	NumeroParcelaRecorrente            *mapper.Field[*string]
	Nparcela                           *mapper.Field[*string]
	IdContratoPrincipal                *mapper.Field[*string]
	PrevisaoContaReceita               *mapper.Field[*string]
	TipoCobranca                       *mapper.Field[*string]
	ParcelaProporcional                *mapper.Field[*string]
	TipoPagamentoCartao                *mapper.Field[*string]
	TituloProtestado                   *mapper.Field[*string]
	DescontoCondicionalValor           *mapper.Field[*string]
	ValidadeDescontoCondicional        *mapper.Field[*string]
	IdNotaGeradaOpc2                   *mapper.Field[*string]
	IdNotaGeradaOpc3                   *mapper.Field[*string]
	IdNotaGeradaOpc4                   *mapper.Field[*string]
	IdLoteGeracaoFinanceiroFatura      *mapper.Field[*string]
	TituloRenegociado                  *mapper.Field[*string]
	IdCobrancaRegua                    *mapper.Field[*string]
	IdLoteCobrancaRegua                *mapper.Field[*string]
	EtapaEnvioRegua                    *mapper.Field[*string]
	StatusCobrancaRegua                *mapper.Field[*string]
	IdsContratosOrigem                 *mapper.Field[*string]
	EmCobranca                         *mapper.Field[*string]
	ValorAberto                        *mapper.Field[*string]
	ValorRecebido                      *mapper.Field[*string]
	PagamentoValor                     *mapper.Field[*string]
	ValorJuros                         *mapper.Field[*string]
	ValorMultas                        *mapper.Field[*string]
	PagamentoData                      *mapper.Field[*string]
	ValorCancelado                     *mapper.Field[*string]
	DataCancelamento                   *mapper.Field[*string]
	OrigemImportacao                   *mapper.Field[*string]
	TituloImportado                    *mapper.Field[*string]
	AguardandoConfirmacaoPagamento     *mapper.Field[*string]
	ParceladoCartao                    *mapper.Field[*string]
	BandeiraPagamento                  *mapper.Field[*string]
	RecebidoViaPix                     *mapper.Field[*string]
	RecebidoPorRecorrencia             *mapper.Field[*string]
	Estornado                          *mapper.Field[*string]
	ContaRecebimento                   *mapper.Field[*int]
	IdRemessa                          *mapper.Field[*string]
	LinhaDigitavel                     *mapper.Field[*string]
	IdRemessaAlteracao                 *mapper.Field[*string]
	MotivoAlteracao                    *mapper.Field[*string]
	PixTxid                            *mapper.Field[*string]
	TipoCobrancaPix                    *mapper.Field[*string]
	PixTxidRecorrente                  *mapper.Field[*string]
	PixStatusRecorrente                *mapper.Field[*string]
	TentativaPixRecorrente             *mapper.Field[*string]
	DataPrevistaTentativaPixRecorrente *mapper.Field[*string]
	LiberaPeriodo                      *mapper.Field[*string]
	IdMotCancelamento                  *mapper.Field[*int]
	IdContrato                         *mapper.Field[*int]
	IdContratoAvulso                   *mapper.Field[*int]
	UltimaAtualizacao                  *mapper.Field[*string]
	BotoesClasseFinan                  *mapper.Field[*string]
	IdContaClassFinan                  *mapper.Field[*int]
	ValorClassFinan                    *mapper.Field[*string]
	GridClasseFinan                    *mapper.Field[*string]
	JsonClassFinan                     *mapper.Field[*string]
	IdNfGerada                         *mapper.Field[*int]
	IdNfOpcional2                      *mapper.Field[*int]
	IdNfOpcional3                      *mapper.Field[*int]
	IdNfOpcional4                      *mapper.Field[*int]
}

func NewAReceberContext(manager interfaces.ISelectManager) (*AReceberContext, error) {
	model := &ContasAReceberModel{}
	context := basetable.NewContext(aReceberTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append fn_areceber fields: %w", err)
	}

	result := &AReceberContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize fn_areceber fields: %w", err)
	}
	return result, nil
}
