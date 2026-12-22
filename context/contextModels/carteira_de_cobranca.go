package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const carteiraDeCobrancaTable = "fn_carteira_cobranca"

type CarteiraDeCobrancaModel struct {
	Id                                    *int    `json:"id"`
	Descricao                             string  `json:"descricao"`
	IdConta                               int     `json:"id_conta"`
	RemoverFundoCapaCarteira              string  `json:"remover_fundo_capa_carteira"`
	TipoRecebimento                       string  `json:"tipo_recebimento"`
	EnviaEmailAoGerarFinan                *string `json:"envia_email_ao_gerar_finan"`
	EnviaPushAoGerarFinan                 *string `json:"envia_push_ao_gerar_finan"`
	ImprimeLigacoesVoip                   *string `json:"imprime_ligacoes_voip"`
	Registrado                            string  `json:"registrado"`
	Ativo                                 string  `json:"ativo"`
	FilialId                              *int    `json:"filial_id"`
	IdConfigAltPagamento                  *int    `json:"id_config_alt_pagamento"`
	PlanejamentoTarifa                    *int    `json:"planejamento_tarifa"`
	LancamentoTarifa                      string  `json:"lancamento_tarifa"`
	ResellerAuthorizationCode             *string `json:"reseller_authorization_code"`
	DiasVencimentoFatura                  *string `json:"dias_vencimento_fatura"`
	CarteiraPadraoFatura                  *int    `json:"carteira_padrao_fatura"`
	UltimaAtualizacao                     *string `json:"ultima_atualizacao"`
	PedidoBaixaAutomaticoRecorenciaCartao string  `json:"pedido_baixa_automatico_recorencia_cartao"`
	Aceite                                *string `json:"aceite"`
	Especie                               *string `json:"especie"`
	EspecieDoc                            *string `json:"especie_doc"`
	Taxa                                  *string `json:"taxa"`
	QuemEmite                             *string `json:"quem_emite"`
	QuemDistribui                         *string `json:"quem_distribui"`
	EnderecoEnvioCobranca                 *string `json:"endereco_envio_cobranca"`
	BoletoLocalAtualiza                   *string `json:"boleto_local_atualiza"`
	LocalPagamento                        *string `json:"local_pagamento"`
	ContadorNn                            *int    `json:"contador_nn"`
	ClasseFuncoes                         *string `json:"classe_funcoes"`
	VersaoIntegracaoBanrisul              *string `json:"versao_integracao_banrisul"`
	NConvenio                             *string `json:"n_convenio"`
	CCedente                              *string `json:"c_cedente"`
	Operacao                              *string `json:"operacao"`
	CodigoEdi7                            *string `json:"codigo_edi7"`
	Carteira                              *string `json:"carteira"`
	SiglaArquivoRemessa                   *string `json:"sigla_arquivo_remessa"`
	VariacaoCarteira                      *string `json:"variacao_carteira"`
	ModalidadeCobranca                    *string `json:"modalidade_cobranca"`
	SicrediByte                           *string `json:"sicredi_byte"`
	SicrediPosto                          *string `json:"sicredi_posto"`
	InicioNossoNumero                     *string `json:"inicio_nosso_numero"`
	NossoNumeroConst1                     *string `json:"nosso_numero_const1"`
	NossoNumeroConst2                     *string `json:"nosso_numero_const2"`
	NossoNumero1                          *string `json:"nosso_numero1"`
	NossoNumero2                          *string `json:"nosso_numero2"`
	ContaCosmos                           *string `json:"conta_cosmos"`
	TipoCarteira                          *string `json:"tipo_carteira"`
	Tipo                                  *string `json:"tipo"`
	UtlizaNumeroParcelaFixo               *string `json:"utliza_numero_parcela_fixo"`
	PedidoBaixaAutomatico                 *string `json:"pedido_baixa_automatico"`
	EnviarPedidoBaixaRenegociados         *string `json:"enviar_pedido_baixa_renegociados"`
	PedidoBaixaAutomaticoRecManual        *string `json:"pedido_baixa_automatico_rec_manual"`
	PedidoBaixaAutomaticoRecCartao        *string `json:"pedido_baixa_automatico_rec_cartao"`
	PedidoBaixaAutomaticoRecPix           *string `json:"pedido_baixa_automatico_rec_pix"`
	AdicionaRemessaAutoAltData            *string `json:"adiciona_remessa_auto_alt_data"`
	RemessaComMensagem                    *string `json:"remessa_com_mensagem"`
	ValidarVencidosRemessa                *string `json:"validar_vencidos_remessa"`
	ValidarRecebidosRemessa               *string `json:"validar_recebidos_remessa"`
	ValidarClientesBloqueados             *string `json:"validar_clientes_bloqueados"`
	ValidarClientesNegativadosRemessa     *string `json:"validar_clientes_negativados_remessa"`
	LRemessa                              *string `json:"l_remessa"`
	LRetorno                              *string `json:"l_retorno"`
	CodigoFlash                           *string `json:"codigo_flash"`
	ContabilizaRetornoFilialEmissao       *string `json:"contabiliza_retorno_filial_emissao"`
	FiltraInicioNn                        string  `json:"filtra_inicio_nn"`
	BaixaAutomatica                       *string `json:"baixa_automatica"`
	BaixaAutomaticaDias                   *string `json:"baixa_automatica_dias"`
	UtilizarBaixaAposVencimento           *string `json:"utilizar_baixa_apos_vencimento"`
	EnviarPedidoBaixaVencimento           *string `json:"enviar_pedido_baixa_vencimento"`
	GatewayNome                           *string `json:"gateway_nome"`
	CodigoCarteira                        *string `json:"codigo_carteira"`
	WorkspaceId                           *string `json:"workspace_id"`
	VersaoApi                             *string `json:"versao_api"`
	ImportadoGateway                      *string `json:"importado_gateway"`
	NovaApi                               *string `json:"nova_api"`
	AmbienteHomologacaoGateway            *string `json:"ambiente_homologacao_gateway"`
	UtilizaCarne                          *string `json:"utiliza_carne"`
	GerenciaClientId                      *string `json:"gerencia_client_id"`
	GerenciaClientSecret                  any     `json:"gerencia_client_secret"`
	DeveloperApplicationKey               *string `json:"developer_application_key"`
	WebhookId                             *string `json:"webhook_id"`
	GerenciaIpCallback                    *string `json:"gerencia_ip_callback"`
	GerenciaIdentificadorConta            *string `json:"gerencia_identificador_conta"`
	NovaIntFortunus                       *string `json:"nova_int_fortunus"`
	GatewayToken                          any     `json:"gateway_token"`
	CarteiraWidepay                       *string `json:"carteira_widepay"`
	GatewayTipoImpressao                  *string `json:"gateway_tipo_impressao"`
	DataCreditoPix                        *string `json:"data_credito_pix"`
	DataCreditoBoleto                     *string `json:"data_credito_boleto"`
	GatewayRetorno                        *string `json:"gateway_retorno"`
	AdicionaObsDescricao                  *string `json:"adiciona_obs_descricao"`
	AdicionaVencDescricao                 *string `json:"adiciona_venc_descricao"`
	DiasLimitePagamentoAposVencimento     *string `json:"dias_limite_pagamento_apos_vencimento"`
	EnviaEmailGerencia                    *string `json:"envia_email_gerencia"`
	NumeroContaF2b                        *string `json:"numero_conta_f2b"`
	NConvenioCredisis                     *string `json:"n_convenio_credisis"`
	UrlCallback                           *string `json:"url_callback"`
	UseWebhookUrlCallback                 string  `json:"use_webhook_url_callback"`
	WebhookUrlCallback                    *string `json:"webhook_url_callback"`
	DataUltimaAtualizacao                 *string `json:"data_ultima_atualizacao"`
	GalaxPayId                            *string `json:"galaxPayId"`
	GalaxPayHash                          *string `json:"galaxPayHash"`
	RecebimentoParcialGateway             *string `json:"recebimento_parcial_gateway"`
	FinalizarCobBf                        *string `json:"finalizar_cob_bf"`
	EspecieDocumentoGerencianet           *string `json:"especie_documento_gerencianet"`
	GeraPixGateway                        *string `json:"gera_pix_gateway"`
	EnviarCobrancaPixWhatsapp             string  `json:"enviar_cobranca_pix_whatsapp"`
	TipoChavePix                          *string `json:"tipo_chave_pix"`
	PixChaveSantander                     *string `json:"pix_chave_santander"`
	DicaChavePixGateway                   *string `json:"dica_chave_pix_gateway"`
	LancaTarifaGateway                    *string `json:"lanca_tarifa_gateway"`
	ValorTarifaGateway                    *string `json:"valor_tarifa_gateway"`
	LancaTarifaPix                        *string `json:"lanca_tarifa_pix"`
	ValorTarifaPix                        *string `json:"valor_tarifa_pix"`
	Timeout                               *string `json:"timeout"`
	ExpireAt                              *string `json:"expire_at"`
	CreditcardGateway                     *string `json:"creditcard_gateway"`
	CreditCardAmbiente                    *string `json:"creditCard_ambiente"`
	VersaoApiCartao                       *string `json:"versao_api_cartao"`
	HabilitarRecorrenciaCartao            *string `json:"habilitar_recorrencia_cartao"`
	CreditcardUser                        *string `json:"creditcard_user"`
	CreditcardSenha                       *string `json:"creditcard_senha"`
	CreditcardSenhassl                    *string `json:"creditcard_senhassl"`
	CreditCardLoja                        *string `json:"creditCard_loja"`
	CreditCardChave                       *string `json:"creditCard_chave"`
	GerenciaIdentificadorContaCard        *string `json:"gerencia_identificador_conta_card"`
	GatewayTokenCard                      any     `json:"gateway_token_card"`
	GerenciaClientIdCard                  *string `json:"gerencia_client_id_card"`
	GerenciaClientSecretCard              any     `json:"gerencia_client_secret_card"`
	GerenciaIpCallbackCard                *string `json:"gerencia_ip_callback_card"`
	IdPlanoVindi                          *string `json:"id_plano_vindi"`
	GalaxPayIdCard                        *string `json:"galaxPayIdCard"`
	GalaxPayHashCard                      *string `json:"galaxPayHashCard"`
	GalaxpayIpCallbackCard                *string `json:"galaxpay_ip_callback_card"`
	TimeoutCreditCard                     *string `json:"timeoutCreditCard"`
	CreditcardSslcert                     any     `json:"creditcard_sslcert"`
	CreditcardSslkey                      any     `json:"creditcard_sslkey"`
	CreditCardLocal                       *string `json:"creditCard_local"`
	CreditCardAutenticar                  *string `json:"creditCard_autenticar"`
	CreditCardCapturar                    *string `json:"creditCard_capturar"`
	CreditCardAutorizar                   *string `json:"creditCard_autorizar"`
	CreditCardTipo                        *string `json:"credit_card_tipo"`
	CreditCardParcelamento                *string `json:"creditCard_parcelamento"`
	CreditCardNparcelas                   *string `json:"creditCard_Nparcelas"`
	CreditCardJuro                        *string `json:"creditCard_juro"`
	CreditCardRepassarTaxa                string  `json:"credit_card_repassar_taxa"`
	TipFeeTransfer                        *string `json:"tip_fee_transfer"`
	CreditCardTaxaEmPagamentos            string  `json:"credit_card_taxa_em_pagamentos"`
	CreditCardPorcentagemTaxa             *string `json:"credit_card_porcentagem_taxa"`
	CreditCardValorTaxa                   *string `json:"credit_card_valor_taxa"`
	CreditcardBanceiraVi                  *string `json:"creditcard_banceira_vi"`
	CreditcardBanceiraMa                  *string `json:"creditcard_banceira_ma"`
	CreditcardBanceiraAm                  *string `json:"creditcard_banceira_am"`
	CreditcardBanceiraEl                  *string `json:"creditcard_banceira_el"`
	CreditcardBanceiraDn                  *string `json:"creditcard_banceira_dn"`
	CreditcardBanceiraDc                  *string `json:"creditcard_banceira_dc"`
	CreditcardBanceiraJc                  *string `json:"creditcard_banceira_jc"`
	CreditcardBanceiraAu                  *string `json:"creditcard_banceira_au"`
	CreditcardBanceiraCa                  *string `json:"creditcard_banceira_ca"`
	DebitoConvenio                        *string `json:"debito_convenio"`
	DebitoCarteiraVinculada               *int    `json:"debito_carteira_vinculada"`
	DebitoClasse                          *string `json:"debito_classe"`
	ValidarVencidosRemessaD               *string `json:"validar_vencidos_remessa_D"`
	DataCreditoDebitoEmConta              *string `json:"data_credito_debito_em_conta"`
	ValorTarifa                           *string `json:"valor_tarifa"`
	SubstrairTarifa                       *string `json:"substrair_tarifa"`
	PixGateway                            *string `json:"pix_gateway"`
	PixAmbiente                           *string `json:"pix_ambiente"`
	PixChave                              *string `json:"pix_chave"`
	PixClientId                           *string `json:"pix_client_id"`
	PixClientSecret                       any     `json:"pix_client_secret"`
	PixTempoValidade                      *string `json:"pix_tempo_validade"`
	PixCertificado                        any     `json:"pix_certificado"`
	PixGerenciaIpCallback                 *string `json:"pix_gerencia_ip_callback"`
	PixModalidade                         *string `json:"pix_modalidade"`
	PermitePagamentoPorChavePix           string  `json:"permite_pagamento_por_chave_pix"`
	EnviarCobrancaPixWhatsappCarteirasPix string  `json:"enviar_cobranca_pix_whatsapp_carteiras_pix"`
	TipoChavePixCarteirasPix              *string `json:"tipo_chave_pix_carteiras_pix"`
	UtilizaPixRecorrente                  *string `json:"utiliza_pix_recorrente"`
	PermiteRetentativasPixRecorrente      *string `json:"permite_retentativas_pix_recorrente"`
	FieldsetDicaConfiguracoesPix          *string `json:"fieldset_dica_configuracoes_pix"`
	LancaTarifaPixModobank                string  `json:"lanca_tarifa_pix_modobank"`
	ValorTarifaPixModobank                *string `json:"valor_tarifa_pix_modobank"`
	JuropMes                              *string `json:"jurop_mes"`
	JurosBoletoJuno                       *string `json:"juros_boleto_juno"`
	Jurop                                 *string `json:"jurop"`
	Jurov                                 *string `json:"jurov"`
	Multap                                *string `json:"multap"`
	Multav                                *string `json:"multav"`
	DescontoV                             *string `json:"desconto_v"`
	DescontoP                             *string `json:"desconto_p"`
	DescontoCondicionalValor              *string `json:"desconto_condicional_valor"`
	DescontoCondicionalPercentual         *string `json:"desconto_condicional_percentual"`
	DataValidadeCondicional               *string `json:"data_validade_condicional"`
	DescontoProporcional                  *string `json:"desconto_proporcional"`
	Protestar                             *string `json:"protestar"`
	Atraso                                *string `json:"atraso"`
	CalcularJuros                         *string `json:"calcular_juros"`
	PermiteAtualizarBoletoAposDataIxc     *string `json:"permite_atualizar_boleto_apos_data_ixc"`
	Instrucao1                            *string `json:"instrucao1"`
	Instrucao2                            *string `json:"instrucao2"`
	Instrucao3                            *string `json:"instrucao3"`
	Instrucao4                            *string `json:"instrucao4"`
	Instrucao5                            *string `json:"instrucao5"`
	Instrucao6                            *string `json:"instrucao6"`
	Instrucao7                            *string `json:"instrucao7"`
	Instrucao8                            *string `json:"instrucao8"`
	ImpInstVencido                        *string `json:"imp_inst_vencido"`
	ImpInstProporcional                   *string `json:"imp_inst_proporcional"`
	ObsFnAreceber                         *string `json:"obs_fn_areceber"`
	ObsAnterior                           *string `json:"obs_anterior"`
	ObsPosterior                          *string `json:"obs_posterior"`
	LImpressao                            *string `json:"l_impressao"`
	FormatoDetalhamentoFatura             *string `json:"formato_detalhamento_fatura"`
	CorFatura                             *string `json:"cor_fatura"`
	InformativeText                       *string `json:"informative_text"`
	ImprimirFilialVenda                   *string `json:"imprimir_filial_venda"`
	ImprimirFilialConta                   *string `json:"imprimir_filial_conta"`
	ConsiderarModeloNaoFiscal             *string `json:"considerar_modelo_nao_fiscal"`
	ImprimeEnderecoBoleto                 *string `json:"imprime_endereco_boleto"`
	ImprimeFoneFaturaD                    *string `json:"imprime_fone_fatura_d"`
	ImpNomeSacadorAvalista                *string `json:"imp_nome_sacador_avalista"`
	ImprimeProdValZero                    *string `json:"imprime_prod_val_zero"`
	ImprimeTipoResolucaoAnatel            *string `json:"imprime_tipo_resolucao_anatel"`
	MaskCpfCnpjImpressaoBoleto            *string `json:"mask_cpf_cnpj_impressao_boleto"`
	MostraCepBeneficiarioImpressao        *string `json:"mostra_cep_beneficiario_impressao"`
	AgruparProdutosPorDescricao           *string `json:"agrupar_produtos_por_descricao"`
	ImprimirBeneficiarioGateway           *string `json:"imprimir_beneficiario_gateway"`
	ObsAdicionalBoleto                    *string `json:"obs_adicional_boleto"`
	ImpNomeBeneficiario                   string  `json:"imp_nome_beneficiario"`
	ImpNomeBeneficiarioRecibo             *string `json:"imp_nome_beneficiario_recibo"`
	BoletosCapaContratos                  *string `json:"boletos_capa_contratos"`
	BoletoCapa                            *string `json:"boleto_capa"`
	BoletoCapaClienteReferencia           *string `json:"boleto_capa_cliente_referencia"`
	FoneClienteCapa                       *string `json:"fone_cliente_capa"`
	BoletoCapaLocal                       *string `json:"boleto_capa_local"`
	BoletoCapaImagem                      any     `json:"boleto_capa_imagem"`
	BoletoCapaX                           *string `json:"boleto_capa_x"`
	BoletoCapaY                           *string `json:"boleto_capa_y"`
	TamanhoQuadroEnderecoX                *string `json:"tamanho_quadro_endereco_x"`
	TamanhoQuadroEnderecoY                *string `json:"tamanho_quadro_endereco_y"`
	TipoBaixa                             *string `json:"tipo_baixa"`
	ValidarJurosMulta                     *string `json:"validar_juros_multa"`
	IdProdutoCobAdicional                 *int    `json:"id_produto_cob_adicional"`
	IdFnAreceberModelo                    *int    `json:"id_fn_areceber_modelo"`
}

type CarteiraDeCobrancaContext struct {
	*basetable.Context[CarteiraDeCobrancaModel]
	Id                                    *mapper.Field[*int]
	Descricao                             *mapper.Field[string]
	IdConta                               *mapper.Field[int]
	RemoverFundoCapaCarteira              *mapper.Field[string]
	TipoRecebimento                       *mapper.Field[string]
	EnviaEmailAoGerarFinan                *mapper.Field[*string]
	EnviaPushAoGerarFinan                 *mapper.Field[*string]
	ImprimeLigacoesVoip                   *mapper.Field[*string]
	Registrado                            *mapper.Field[string]
	Ativo                                 *mapper.Field[string]
	FilialId                              *mapper.Field[*int]
	IdConfigAltPagamento                  *mapper.Field[*int]
	PlanejamentoTarifa                    *mapper.Field[*int]
	LancamentoTarifa                      *mapper.Field[string]
	ResellerAuthorizationCode             *mapper.Field[*string]
	DiasVencimentoFatura                  *mapper.Field[*string]
	CarteiraPadraoFatura                  *mapper.Field[*int]
	UltimaAtualizacao                     *mapper.Field[*string]
	PedidoBaixaAutomaticoRecorenciaCartao *mapper.Field[string]
	Aceite                                *mapper.Field[*string]
	Especie                               *mapper.Field[*string]
	EspecieDoc                            *mapper.Field[*string]
	Taxa                                  *mapper.Field[*string]
	QuemEmite                             *mapper.Field[*string]
	QuemDistribui                         *mapper.Field[*string]
	EnderecoEnvioCobranca                 *mapper.Field[*string]
	BoletoLocalAtualiza                   *mapper.Field[*string]
	LocalPagamento                        *mapper.Field[*string]
	ContadorNn                            *mapper.Field[*int]
	ClasseFuncoes                         *mapper.Field[*string]
	VersaoIntegracaoBanrisul              *mapper.Field[*string]
	NConvenio                             *mapper.Field[*string]
	CCedente                              *mapper.Field[*string]
	Operacao                              *mapper.Field[*string]
	CodigoEdi7                            *mapper.Field[*string]
	Carteira                              *mapper.Field[*string]
	SiglaArquivoRemessa                   *mapper.Field[*string]
	VariacaoCarteira                      *mapper.Field[*string]
	ModalidadeCobranca                    *mapper.Field[*string]
	SicrediByte                           *mapper.Field[*string]
	SicrediPosto                          *mapper.Field[*string]
	InicioNossoNumero                     *mapper.Field[*string]
	NossoNumeroConst1                     *mapper.Field[*string]
	NossoNumeroConst2                     *mapper.Field[*string]
	NossoNumero1                          *mapper.Field[*string]
	NossoNumero2                          *mapper.Field[*string]
	ContaCosmos                           *mapper.Field[*string]
	TipoCarteira                          *mapper.Field[*string]
	Tipo                                  *mapper.Field[*string]
	UtlizaNumeroParcelaFixo               *mapper.Field[*string]
	PedidoBaixaAutomatico                 *mapper.Field[*string]
	EnviarPedidoBaixaRenegociados         *mapper.Field[*string]
	PedidoBaixaAutomaticoRecManual        *mapper.Field[*string]
	PedidoBaixaAutomaticoRecCartao        *mapper.Field[*string]
	PedidoBaixaAutomaticoRecPix           *mapper.Field[*string]
	AdicionaRemessaAutoAltData            *mapper.Field[*string]
	RemessaComMensagem                    *mapper.Field[*string]
	ValidarVencidosRemessa                *mapper.Field[*string]
	ValidarRecebidosRemessa               *mapper.Field[*string]
	ValidarClientesBloqueados             *mapper.Field[*string]
	ValidarClientesNegativadosRemessa     *mapper.Field[*string]
	LRemessa                              *mapper.Field[*string]
	LRetorno                              *mapper.Field[*string]
	CodigoFlash                           *mapper.Field[*string]
	ContabilizaRetornoFilialEmissao       *mapper.Field[*string]
	FiltraInicioNn                        *mapper.Field[string]
	BaixaAutomatica                       *mapper.Field[*string]
	BaixaAutomaticaDias                   *mapper.Field[*string]
	UtilizarBaixaAposVencimento           *mapper.Field[*string]
	EnviarPedidoBaixaVencimento           *mapper.Field[*string]
	GatewayNome                           *mapper.Field[*string]
	CodigoCarteira                        *mapper.Field[*string]
	WorkspaceId                           *mapper.Field[*string]
	VersaoApi                             *mapper.Field[*string]
	ImportadoGateway                      *mapper.Field[*string]
	NovaApi                               *mapper.Field[*string]
	AmbienteHomologacaoGateway            *mapper.Field[*string]
	UtilizaCarne                          *mapper.Field[*string]
	GerenciaClientId                      *mapper.Field[*string]
	GerenciaClientSecret                  *mapper.Field[any]
	DeveloperApplicationKey               *mapper.Field[*string]
	WebhookId                             *mapper.Field[*string]
	GerenciaIpCallback                    *mapper.Field[*string]
	GerenciaIdentificadorConta            *mapper.Field[*string]
	NovaIntFortunus                       *mapper.Field[*string]
	GatewayToken                          *mapper.Field[any]
	CarteiraWidepay                       *mapper.Field[*string]
	GatewayTipoImpressao                  *mapper.Field[*string]
	DataCreditoPix                        *mapper.Field[*string]
	DataCreditoBoleto                     *mapper.Field[*string]
	GatewayRetorno                        *mapper.Field[*string]
	AdicionaObsDescricao                  *mapper.Field[*string]
	AdicionaVencDescricao                 *mapper.Field[*string]
	DiasLimitePagamentoAposVencimento     *mapper.Field[*string]
	EnviaEmailGerencia                    *mapper.Field[*string]
	NumeroContaF2b                        *mapper.Field[*string]
	NConvenioCredisis                     *mapper.Field[*string]
	UrlCallback                           *mapper.Field[*string]
	UseWebhookUrlCallback                 *mapper.Field[string]
	WebhookUrlCallback                    *mapper.Field[*string]
	DataUltimaAtualizacao                 *mapper.Field[*string]
	GalaxPayId                            *mapper.Field[*string]
	GalaxPayHash                          *mapper.Field[*string]
	RecebimentoParcialGateway             *mapper.Field[*string]
	FinalizarCobBf                        *mapper.Field[*string]
	EspecieDocumentoGerencianet           *mapper.Field[*string]
	GeraPixGateway                        *mapper.Field[*string]
	EnviarCobrancaPixWhatsapp             *mapper.Field[string]
	TipoChavePix                          *mapper.Field[*string]
	PixChaveSantander                     *mapper.Field[*string]
	DicaChavePixGateway                   *mapper.Field[*string]
	LancaTarifaGateway                    *mapper.Field[*string]
	ValorTarifaGateway                    *mapper.Field[*string]
	LancaTarifaPix                        *mapper.Field[*string]
	ValorTarifaPix                        *mapper.Field[*string]
	Timeout                               *mapper.Field[*string]
	ExpireAt                              *mapper.Field[*string]
	CreditcardGateway                     *mapper.Field[*string]
	CreditCardAmbiente                    *mapper.Field[*string]
	VersaoApiCartao                       *mapper.Field[*string]
	HabilitarRecorrenciaCartao            *mapper.Field[*string]
	CreditcardUser                        *mapper.Field[*string]
	CreditcardSenha                       *mapper.Field[*string]
	CreditcardSenhassl                    *mapper.Field[*string]
	CreditCardLoja                        *mapper.Field[*string]
	CreditCardChave                       *mapper.Field[*string]
	GerenciaIdentificadorContaCard        *mapper.Field[*string]
	GatewayTokenCard                      *mapper.Field[any]
	GerenciaClientIdCard                  *mapper.Field[*string]
	GerenciaClientSecretCard              *mapper.Field[any]
	GerenciaIpCallbackCard                *mapper.Field[*string]
	IdPlanoVindi                          *mapper.Field[*string]
	GalaxPayIdCard                        *mapper.Field[*string]
	GalaxPayHashCard                      *mapper.Field[*string]
	GalaxpayIpCallbackCard                *mapper.Field[*string]
	TimeoutCreditCard                     *mapper.Field[*string]
	CreditcardSslcert                     *mapper.Field[any]
	CreditcardSslkey                      *mapper.Field[any]
	CreditCardLocal                       *mapper.Field[*string]
	CreditCardAutenticar                  *mapper.Field[*string]
	CreditCardCapturar                    *mapper.Field[*string]
	CreditCardAutorizar                   *mapper.Field[*string]
	CreditCardTipo                        *mapper.Field[*string]
	CreditCardParcelamento                *mapper.Field[*string]
	CreditCardNparcelas                   *mapper.Field[*string]
	CreditCardJuro                        *mapper.Field[*string]
	CreditCardRepassarTaxa                *mapper.Field[string]
	TipFeeTransfer                        *mapper.Field[*string]
	CreditCardTaxaEmPagamentos            *mapper.Field[string]
	CreditCardPorcentagemTaxa             *mapper.Field[*string]
	CreditCardValorTaxa                   *mapper.Field[*string]
	CreditcardBanceiraVi                  *mapper.Field[*string]
	CreditcardBanceiraMa                  *mapper.Field[*string]
	CreditcardBanceiraAm                  *mapper.Field[*string]
	CreditcardBanceiraEl                  *mapper.Field[*string]
	CreditcardBanceiraDn                  *mapper.Field[*string]
	CreditcardBanceiraDc                  *mapper.Field[*string]
	CreditcardBanceiraJc                  *mapper.Field[*string]
	CreditcardBanceiraAu                  *mapper.Field[*string]
	CreditcardBanceiraCa                  *mapper.Field[*string]
	DebitoConvenio                        *mapper.Field[*string]
	DebitoCarteiraVinculada               *mapper.Field[*int]
	DebitoClasse                          *mapper.Field[*string]
	ValidarVencidosRemessaD               *mapper.Field[*string]
	DataCreditoDebitoEmConta              *mapper.Field[*string]
	ValorTarifa                           *mapper.Field[*string]
	SubstrairTarifa                       *mapper.Field[*string]
	PixGateway                            *mapper.Field[*string]
	PixAmbiente                           *mapper.Field[*string]
	PixChave                              *mapper.Field[*string]
	PixClientId                           *mapper.Field[*string]
	PixClientSecret                       *mapper.Field[any]
	PixTempoValidade                      *mapper.Field[*string]
	PixCertificado                        *mapper.Field[any]
	PixGerenciaIpCallback                 *mapper.Field[*string]
	PixModalidade                         *mapper.Field[*string]
	PermitePagamentoPorChavePix           *mapper.Field[string]
	EnviarCobrancaPixWhatsappCarteirasPix *mapper.Field[string]
	TipoChavePixCarteirasPix              *mapper.Field[*string]
	UtilizaPixRecorrente                  *mapper.Field[*string]
	PermiteRetentativasPixRecorrente      *mapper.Field[*string]
	FieldsetDicaConfiguracoesPix          *mapper.Field[*string]
	LancaTarifaPixModobank                *mapper.Field[string]
	ValorTarifaPixModobank                *mapper.Field[*string]
	JuropMes                              *mapper.Field[*string]
	JurosBoletoJuno                       *mapper.Field[*string]
	Jurop                                 *mapper.Field[*string]
	Jurov                                 *mapper.Field[*string]
	Multap                                *mapper.Field[*string]
	Multav                                *mapper.Field[*string]
	DescontoV                             *mapper.Field[*string]
	DescontoP                             *mapper.Field[*string]
	DescontoCondicionalValor              *mapper.Field[*string]
	DescontoCondicionalPercentual         *mapper.Field[*string]
	DataValidadeCondicional               *mapper.Field[*string]
	DescontoProporcional                  *mapper.Field[*string]
	Protestar                             *mapper.Field[*string]
	Atraso                                *mapper.Field[*string]
	CalcularJuros                         *mapper.Field[*string]
	PermiteAtualizarBoletoAposDataIxc     *mapper.Field[*string]
	Instrucao1                            *mapper.Field[*string]
	Instrucao2                            *mapper.Field[*string]
	Instrucao3                            *mapper.Field[*string]
	Instrucao4                            *mapper.Field[*string]
	Instrucao5                            *mapper.Field[*string]
	Instrucao6                            *mapper.Field[*string]
	Instrucao7                            *mapper.Field[*string]
	Instrucao8                            *mapper.Field[*string]
	ImpInstVencido                        *mapper.Field[*string]
	ImpInstProporcional                   *mapper.Field[*string]
	ObsFnAreceber                         *mapper.Field[*string]
	ObsAnterior                           *mapper.Field[*string]
	ObsPosterior                          *mapper.Field[*string]
	LImpressao                            *mapper.Field[*string]
	FormatoDetalhamentoFatura             *mapper.Field[*string]
	CorFatura                             *mapper.Field[*string]
	InformativeText                       *mapper.Field[*string]
	ImprimirFilialVenda                   *mapper.Field[*string]
	ImprimirFilialConta                   *mapper.Field[*string]
	ConsiderarModeloNaoFiscal             *mapper.Field[*string]
	ImprimeEnderecoBoleto                 *mapper.Field[*string]
	ImprimeFoneFaturaD                    *mapper.Field[*string]
	ImpNomeSacadorAvalista                *mapper.Field[*string]
	ImprimeProdValZero                    *mapper.Field[*string]
	ImprimeTipoResolucaoAnatel            *mapper.Field[*string]
	MaskCpfCnpjImpressaoBoleto            *mapper.Field[*string]
	MostraCepBeneficiarioImpressao        *mapper.Field[*string]
	AgruparProdutosPorDescricao           *mapper.Field[*string]
	ImprimirBeneficiarioGateway           *mapper.Field[*string]
	ObsAdicionalBoleto                    *mapper.Field[*string]
	ImpNomeBeneficiario                   *mapper.Field[string]
	ImpNomeBeneficiarioRecibo             *mapper.Field[*string]
	BoletosCapaContratos                  *mapper.Field[*string]
	BoletoCapa                            *mapper.Field[*string]
	BoletoCapaClienteReferencia           *mapper.Field[*string]
	FoneClienteCapa                       *mapper.Field[*string]
	BoletoCapaLocal                       *mapper.Field[*string]
	BoletoCapaImagem                      *mapper.Field[any]
	BoletoCapaX                           *mapper.Field[*string]
	BoletoCapaY                           *mapper.Field[*string]
	TamanhoQuadroEnderecoX                *mapper.Field[*string]
	TamanhoQuadroEnderecoY                *mapper.Field[*string]
	TipoBaixa                             *mapper.Field[*string]
	ValidarJurosMulta                     *mapper.Field[*string]
	IdProdutoCobAdicional                 *mapper.Field[*int]
	IdFnAreceberModelo                    *mapper.Field[*int]
}

func NewCarteiraDeCobrancaContext(manager interfaces.ISelectManager) (*CarteiraDeCobrancaContext, error) {
	model := &CarteiraDeCobrancaModel{}
	context := basetable.NewContext(carteiraDeCobrancaTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append fn_carteira_cobranca fields: %w", err)
	}

	result := &CarteiraDeCobrancaContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize fn_carteira_cobranca fields: %w", err)
	}
	return result, nil
}
