package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const contratoDoClienteTable = "cliente_contrato"

type ContratoDoClienteModel struct {
	Id                                  *int    `json:"id"`
	IdCliente                           int     `json:"id_cliente"`
	IdVdContrato                        int     `json:"id_vd_contrato"`
	Contrato                            string  `json:"contrato"`
	IdTipoContrato                      int     `json:"id_tipo_contrato"`
	IdModelo                            int     `json:"id_modelo"`
	IdFilial                            int     `json:"id_filial"`
	Data                                string  `json:"data"`
	IdTipoDocumento                     int     `json:"id_tipo_documento"`
	IdCarteiraCobranca                  int     `json:"id_carteira_cobranca"`
	IdVendedor                          int     `json:"id_vendedor"`
	EnderecoPadraoCliente               string  `json:"endereco_padrao_cliente"`
	Tipo                                string  `json:"tipo"`
	EstratoSocialCol                    *string `json:"estrato_social_col"`
	DescricaoAuxPlanoVenda              *string `json:"descricao_aux_plano_venda"`
	AssinaturaDigital                   *string `json:"assinatura_digital"`
	IntegracaoAssinaturaDigital         *string `json:"integracao_assinatura_digital"`
	LiberacaoBloqueioManual             *string `json:"liberacao_bloqueio_manual"`
	IndicacaoContratoId                 *int    `json:"indicacao_contrato_id"`
	DataAssinatura                      *string `json:"data_assinatura"`
	IsentarContrato                     *string `json:"isentar_contrato"`
	DataAtivacao                        *string `json:"data_ativacao"`
	SituacaoFinanceiraContrato          *string `json:"situacao_financeira_contrato"`
	DataRenovacao                       *string `json:"data_renovacao"`
	PagoAteData                         *string `json:"pago_ate_data"`
	Status                              *string `json:"status"`
	StatusInternet                      *string `json:"status_internet"`
	StatusVelocidade                    *string `json:"status_velocidade"`
	TipoProdutosPlano                   *string `json:"tipo_produtos_plano"`
	MotivoInclusao                      *string `json:"motivo_inclusao"`
	IdMotivoInclusao                    *int    `json:"id_motivo_inclusao"`
	IdIndexadorReajuste                 *int    `json:"id_indexador_reajuste"`
	UrlAssinaturaDigital                *string `json:"url_assinatura_digital"`
	TokenAssinaturaDigital              *string `json:"token_assinatura_digital"`
	Moeda                               *int    `json:"moeda"`
	Comissao                            *string `json:"comissao"`
	CcPrevisao                          string  `json:"cc_previsao"`
	TipoCobranca                        string  `json:"tipo_cobranca"`
	IdContratoPrincipal                 *int    `json:"id_contrato_principal"`
	RenovacaoAutomatica                 string  `json:"renovacao_automatica"`
	GerarFinanAssinDigitalContrato      *string `json:"gerar_finan_assin_digital_contrato"`
	AgruparFinanceiroContrato           *string `json:"agrupar_financeiro_contrato"`
	AplicarDescontoTempoBloqueio        *string `json:"aplicar_desconto_tempo_bloqueio"`
	NumParcelasAtraso                   *string `json:"num_parcelas_atraso"`
	ContratoRecorrencia                 *string `json:"contrato_recorrencia"`
	CreditCardRecorrenteBandeiraCartao  *string `json:"credit_card_recorrente_bandeira_cartao"`
	CreditCardRecorrenteToken           *string `json:"credit_card_recorrente_token"`
	IdsContratosRecorrencia             *string `json:"ids_contratos_recorrencia"`
	StatusRecorrencia                   *string `json:"status_recorrencia"`
	BaseGeracaoTipoDoc                  string  `json:"base_geracao_tipo_doc"`
	TipoDocOpc                          *int    `json:"tipo_doc_opc"`
	TipoDocOpc2                         *int    `json:"tipo_doc_opc2"`
	TipoDocOpc3                         *int    `json:"tipo_doc_opc3"`
	TipoDocOpc4                         *int    `json:"tipo_doc_opc4"`
	NfInfoAdicionais                    *string `json:"nf_info_adicionais"`
	IdTipoDocAtiv                       *int    `json:"id_tipo_doc_ativ"`
	IdProdutoAtiv                       *int    `json:"id_produto_ativ"`
	TaxaInstalacao                      *string `json:"taxa_instalacao"`
	IdCondPagAtiv                       *int    `json:"id_cond_pag_ativ"`
	IdResponsavel                       *int    `json:"id_responsavel"`
	IdVendedorAtiv                      *int    `json:"id_vendedor_ativ"`
	AtivacaoNumeroParcelas              *string `json:"ativacao_numero_parcelas"`
	AtivacaoVencimentos                 *string `json:"ativacao_vencimentos"`
	BtnNfAtivacao                       *string `json:"btn_nf_ativacao"`
	AtivacaoValorParcela                *string `json:"ativacao_valor_parcela"`
	Fidelidade                          *string `json:"fidelidade"`
	DataExpiracao                       *string `json:"data_expiracao"`
	DicaDataExpiracao                   *string `json:"dica_data_expiracao"`
	DescontoFidelidade                  *string `json:"desconto_fidelidade"`
	IdInstalador                        *int    `json:"id_instalador"`
	TaxaImprodutiva                     *string `json:"taxa_improdutiva"`
	VencPersonalizado                   *string `json:"venc_personalizado"`
	ComEntrada                          *string `json:"com_entrada"`
	DiaFixoVencimento                   *string `json:"dia_fixo_vencimento"`
	TipoCondicaoPag                     *string `json:"tipo_condicao_pag"`
	BloqueioAutomatico                  string  `json:"bloqueio_automatico"`
	NaoBloquearAte                      *string `json:"nao_bloquear_ate"`
	AvisoAtraso                         string  `json:"aviso_atraso"`
	NaoAvisarAte                        *string `json:"nao_avisar_ate"`
	DesbloqueioConfianca                *string `json:"desbloqueio_confianca"`
	DesbloqueioConfiancaAtivo           *string `json:"desbloqueio_confianca_ativo"`
	RestricaoAutoDesbloqueio            *string `json:"restricao_auto_desbloqueio"`
	MotivoRestricaoAutoDesbloq          *string `json:"motivo_restricao_auto_desbloq"`
	Obs                                 *string `json:"obs"`
	NaoSuspParcAte                      *string `json:"nao_susp_parc_ate"`
	LiberacaoSuspensaoParcial           *string `json:"liberacao_suspensao_parcial"`
	UtilizandoAutoLiberaSuspParc        *string `json:"utilizando_auto_libera_susp_parc"`
	RestricaoAutoLiberaSuspParcial      *string `json:"restricao_auto_libera_susp_parcial"`
	MotivoRestriAutoLiberaParc          *string `json:"motivo_restri_auto_libera_parc"`
	ContratoSuspenso                    *string `json:"contrato_suspenso"`
	DataInicialSuspensao                *string `json:"data_inicial_suspensao"`
	DataFinalSuspensao                  *string `json:"data_final_suspensao"`
	DataAcessoDesativado                *string `json:"data_acesso_desativado"`
	FieldsetMensagemAtencaoIrreversivel *string `json:"fieldset_mensagem_atencao_irreversivel"`
	DataCancelamento                    *string `json:"data_cancelamento"`
	IdResponsavelCancelamento           *int    `json:"id_responsavel_cancelamento"`
	MotivoCancelamento                  *int    `json:"motivo_cancelamento"`
	MotivoAdicional                     *int    `json:"motivo_adicional"`
	ConcorrenteMotAdicional             *int    `json:"concorrente_mot_adicional"`
	ObsCancelamento                     *string `json:"obs_cancelamento"`
	TempoPermanencia                    *string `json:"tempo_permanencia"`
	DicaTmp                             *string `json:"dica_tmp"`
	OrigemCancelamento                  *string `json:"origem_cancelamento"`
	DataNegativacao                     *string `json:"data_negativacao"`
	IdResponsavelNegativacao            *int    `json:"id_responsavel_negativacao"`
	ProtocoloNegativacao                *string `json:"protocolo_negativacao"`
	IdMotivoNegativacao                 *int    `json:"id_motivo_negativacao"`
	ObsNegativacao                      *string `json:"obs_negativacao"`
	DataDesistencia                     *string `json:"data_desistencia"`
	IdResponsavelDesistencia            *int    `json:"id_responsavel_desistencia"`
	MotivoDesistencia                   *int    `json:"motivo_desistencia"`
	ObsDesistencia                      *string `json:"obs_desistencia"`
	ObsContrato                         *string `json:"obs_contrato"`
	AlertaContrato                      *string `json:"alerta_contrato"`
	ImpRealizado                        *string `json:"imp_realizado"`
	ImpInicial                          *string `json:"imp_inicial"`
	ImpCarteira                         *string `json:"imp_carteira"`
	ImpImportacao                       *string `json:"imp_importacao"`
	ImpTreinamento                      *string `json:"imp_treinamento"`
	ImpRede                             *string `json:"imp_rede"`
	ImpBkp                              *string `json:"imp_bkp"`
	ImpObs                              *string `json:"imp_obs"`
	ImpFinal                            *string `json:"imp_final"`
	ImpStatus                           *string `json:"imp_status"`
	ImpMotivo                           *string `json:"imp_motivo"`
	DtUltBloqAuto                       *string `json:"dt_ult_bloq_auto"`
	DtUltBloqManual                     *string `json:"dt_ult_bloq_manual"`
	DtUltDesbloqAuto                    *string `json:"dt_ult_desbloq_auto"`
	DtUltDesbloqManual                  *string `json:"dt_ult_desbloq_manual"`
	DtUltFinanAtraso                    *string `json:"dt_ult_finan_atraso"`
	DtUltDesBloqConf                    *string `json:"dt_ult_des_bloq_conf"`
	DtUltLiberacaoSuspParc              *string `json:"dt_ult_liberacao_susp_parc"`
	DtUltAtivacao                       *string `json:"dt_ult_ativacao"`
	DtUtlNegativacao                    *string `json:"dt_utl_negativacao"`
	DtUltDesiste                        *string `json:"dt_ult_desiste"`
	DataCadastroSistema                 *string `json:"data_cadastro_sistema"`
	UltimaAtualizacao                   *string `json:"ultima_atualizacao"`
	DataRetomadaContrato                *string `json:"data_retomada_contrato"`
	EnderecoPadraoAlert                 *string `json:"endereco_padrao_alert"`
	IdCondominio                        *int    `json:"id_condominio"`
	CondominioNovo                      *int    `json:"condominio_novo"`
	Bloco                               *string `json:"bloco"`
	BlocoNovo                           *string `json:"bloco_novo"`
	Apartamento                         *string `json:"apartamento"`
	ApartamentoNovo                     *string `json:"apartamento_novo"`
	Cep                                 *string `json:"cep"`
	CepNovo                             *string `json:"cep_novo"`
	Endereco                            *string `json:"endereco"`
	EnderecoNovo                        *string `json:"endereco_novo"`
	Numero                              *string `json:"numero"`
	NumeroNovo                          *string `json:"numero_novo"`
	Bairro                              *string `json:"bairro"`
	BairroNovo                          *string `json:"bairro_novo"`
	Cidade                              *int    `json:"cidade"`
	CidadeNovo                          *int    `json:"cidade_novo"`
	Complemento                         *string `json:"complemento"`
	ComplementoNovo                     *string `json:"complemento_novo"`
	Referencia                          *string `json:"referencia"`
	ReferenciaNovo                      *string `json:"referencia_novo"`
	Latitude                            *string `json:"latitude"`
	LatitudeNovo                        *string `json:"latitude_novo"`
	Longitude                           *string `json:"longitude"`
	LongitudeNovo                       *string `json:"longitude_novo"`
	TipoLocalidade                      *string `json:"tipo_localidade"`
	Avalista1                           *int    `json:"avalista_1"`
	Avalista2                           *int    `json:"avalista_2"`
	TestemunhaAssinaturaDigital         *int    `json:"testemunha_assinatura_digital"`
	EmailAssinaturaDigital              *string `json:"email_assinatura_digital"`
	ContatoAssinaturaDigital            *string `json:"contato_assinatura_digital"`
	DocumentPhoto                       *string `json:"document_photo"`
	SelfiePhoto                         *string `json:"selfie_photo"`
}

type ContratoDoClienteContext struct {
	*basetable.Context[ContratoDoClienteModel]
	Id                                  *mapper.Field[*int]
	IdCliente                           *mapper.Field[int]
	IdVdContrato                        *mapper.Field[int]
	Contrato                            *mapper.Field[string]
	IdTipoContrato                      *mapper.Field[int]
	IdModelo                            *mapper.Field[int]
	IdFilial                            *mapper.Field[int]
	Data                                *mapper.Field[string]
	IdTipoDocumento                     *mapper.Field[int]
	IdCarteiraCobranca                  *mapper.Field[int]
	IdVendedor                          *mapper.Field[int]
	EnderecoPadraoCliente               *mapper.Field[string]
	Tipo                                *mapper.Field[string]
	EstratoSocialCol                    *mapper.Field[*string]
	DescricaoAuxPlanoVenda              *mapper.Field[*string]
	AssinaturaDigital                   *mapper.Field[*string]
	IntegracaoAssinaturaDigital         *mapper.Field[*string]
	LiberacaoBloqueioManual             *mapper.Field[*string]
	IndicacaoContratoId                 *mapper.Field[*int]
	DataAssinatura                      *mapper.Field[*string]
	IsentarContrato                     *mapper.Field[*string]
	DataAtivacao                        *mapper.Field[*string]
	SituacaoFinanceiraContrato          *mapper.Field[*string]
	DataRenovacao                       *mapper.Field[*string]
	PagoAteData                         *mapper.Field[*string]
	Status                              *mapper.Field[*string]
	StatusInternet                      *mapper.Field[*string]
	StatusVelocidade                    *mapper.Field[*string]
	TipoProdutosPlano                   *mapper.Field[*string]
	MotivoInclusao                      *mapper.Field[*string]
	IdMotivoInclusao                    *mapper.Field[*int]
	IdIndexadorReajuste                 *mapper.Field[*int]
	UrlAssinaturaDigital                *mapper.Field[*string]
	TokenAssinaturaDigital              *mapper.Field[*string]
	Moeda                               *mapper.Field[*int]
	Comissao                            *mapper.Field[*string]
	CcPrevisao                          *mapper.Field[string]
	TipoCobranca                        *mapper.Field[string]
	IdContratoPrincipal                 *mapper.Field[*int]
	RenovacaoAutomatica                 *mapper.Field[string]
	GerarFinanAssinDigitalContrato      *mapper.Field[*string]
	AgruparFinanceiroContrato           *mapper.Field[*string]
	AplicarDescontoTempoBloqueio        *mapper.Field[*string]
	NumParcelasAtraso                   *mapper.Field[*string]
	ContratoRecorrencia                 *mapper.Field[*string]
	CreditCardRecorrenteBandeiraCartao  *mapper.Field[*string]
	CreditCardRecorrenteToken           *mapper.Field[*string]
	IdsContratosRecorrencia             *mapper.Field[*string]
	StatusRecorrencia                   *mapper.Field[*string]
	BaseGeracaoTipoDoc                  *mapper.Field[string]
	TipoDocOpc                          *mapper.Field[*int]
	TipoDocOpc2                         *mapper.Field[*int]
	TipoDocOpc3                         *mapper.Field[*int]
	TipoDocOpc4                         *mapper.Field[*int]
	NfInfoAdicionais                    *mapper.Field[*string]
	IdTipoDocAtiv                       *mapper.Field[*int]
	IdProdutoAtiv                       *mapper.Field[*int]
	TaxaInstalacao                      *mapper.Field[*string]
	IdCondPagAtiv                       *mapper.Field[*int]
	IdResponsavel                       *mapper.Field[*int]
	IdVendedorAtiv                      *mapper.Field[*int]
	AtivacaoNumeroParcelas              *mapper.Field[*string]
	AtivacaoVencimentos                 *mapper.Field[*string]
	BtnNfAtivacao                       *mapper.Field[*string]
	AtivacaoValorParcela                *mapper.Field[*string]
	Fidelidade                          *mapper.Field[*string]
	DataExpiracao                       *mapper.Field[*string]
	DicaDataExpiracao                   *mapper.Field[*string]
	DescontoFidelidade                  *mapper.Field[*string]
	IdInstalador                        *mapper.Field[*int]
	TaxaImprodutiva                     *mapper.Field[*string]
	VencPersonalizado                   *mapper.Field[*string]
	ComEntrada                          *mapper.Field[*string]
	DiaFixoVencimento                   *mapper.Field[*string]
	TipoCondicaoPag                     *mapper.Field[*string]
	BloqueioAutomatico                  *mapper.Field[string]
	NaoBloquearAte                      *mapper.Field[*string]
	AvisoAtraso                         *mapper.Field[string]
	NaoAvisarAte                        *mapper.Field[*string]
	DesbloqueioConfianca                *mapper.Field[*string]
	DesbloqueioConfiancaAtivo           *mapper.Field[*string]
	RestricaoAutoDesbloqueio            *mapper.Field[*string]
	MotivoRestricaoAutoDesbloq          *mapper.Field[*string]
	Obs                                 *mapper.Field[*string]
	NaoSuspParcAte                      *mapper.Field[*string]
	LiberacaoSuspensaoParcial           *mapper.Field[*string]
	UtilizandoAutoLiberaSuspParc        *mapper.Field[*string]
	RestricaoAutoLiberaSuspParcial      *mapper.Field[*string]
	MotivoRestriAutoLiberaParc          *mapper.Field[*string]
	ContratoSuspenso                    *mapper.Field[*string]
	DataInicialSuspensao                *mapper.Field[*string]
	DataFinalSuspensao                  *mapper.Field[*string]
	DataAcessoDesativado                *mapper.Field[*string]
	FieldsetMensagemAtencaoIrreversivel *mapper.Field[*string]
	DataCancelamento                    *mapper.Field[*string]
	IdResponsavelCancelamento           *mapper.Field[*int]
	MotivoCancelamento                  *mapper.Field[*int]
	MotivoAdicional                     *mapper.Field[*int]
	ConcorrenteMotAdicional             *mapper.Field[*int]
	ObsCancelamento                     *mapper.Field[*string]
	TempoPermanencia                    *mapper.Field[*string]
	DicaTmp                             *mapper.Field[*string]
	OrigemCancelamento                  *mapper.Field[*string]
	DataNegativacao                     *mapper.Field[*string]
	IdResponsavelNegativacao            *mapper.Field[*int]
	ProtocoloNegativacao                *mapper.Field[*string]
	IdMotivoNegativacao                 *mapper.Field[*int]
	ObsNegativacao                      *mapper.Field[*string]
	DataDesistencia                     *mapper.Field[*string]
	IdResponsavelDesistencia            *mapper.Field[*int]
	MotivoDesistencia                   *mapper.Field[*int]
	ObsDesistencia                      *mapper.Field[*string]
	ObsContrato                         *mapper.Field[*string]
	AlertaContrato                      *mapper.Field[*string]
	ImpRealizado                        *mapper.Field[*string]
	ImpInicial                          *mapper.Field[*string]
	ImpCarteira                         *mapper.Field[*string]
	ImpImportacao                       *mapper.Field[*string]
	ImpTreinamento                      *mapper.Field[*string]
	ImpRede                             *mapper.Field[*string]
	ImpBkp                              *mapper.Field[*string]
	ImpObs                              *mapper.Field[*string]
	ImpFinal                            *mapper.Field[*string]
	ImpStatus                           *mapper.Field[*string]
	ImpMotivo                           *mapper.Field[*string]
	DtUltBloqAuto                       *mapper.Field[*string]
	DtUltBloqManual                     *mapper.Field[*string]
	DtUltDesbloqAuto                    *mapper.Field[*string]
	DtUltDesbloqManual                  *mapper.Field[*string]
	DtUltFinanAtraso                    *mapper.Field[*string]
	DtUltDesBloqConf                    *mapper.Field[*string]
	DtUltLiberacaoSuspParc              *mapper.Field[*string]
	DtUltAtivacao                       *mapper.Field[*string]
	DtUtlNegativacao                    *mapper.Field[*string]
	DtUltDesiste                        *mapper.Field[*string]
	DataCadastroSistema                 *mapper.Field[*string]
	UltimaAtualizacao                   *mapper.Field[*string]
	DataRetomadaContrato                *mapper.Field[*string]
	EnderecoPadraoAlert                 *mapper.Field[*string]
	IdCondominio                        *mapper.Field[*int]
	CondominioNovo                      *mapper.Field[*int]
	Bloco                               *mapper.Field[*string]
	BlocoNovo                           *mapper.Field[*string]
	Apartamento                         *mapper.Field[*string]
	ApartamentoNovo                     *mapper.Field[*string]
	Cep                                 *mapper.Field[*string]
	CepNovo                             *mapper.Field[*string]
	Endereco                            *mapper.Field[*string]
	EnderecoNovo                        *mapper.Field[*string]
	Numero                              *mapper.Field[*string]
	NumeroNovo                          *mapper.Field[*string]
	Bairro                              *mapper.Field[*string]
	BairroNovo                          *mapper.Field[*string]
	Cidade                              *mapper.Field[*int]
	CidadeNovo                          *mapper.Field[*int]
	Complemento                         *mapper.Field[*string]
	ComplementoNovo                     *mapper.Field[*string]
	Referencia                          *mapper.Field[*string]
	ReferenciaNovo                      *mapper.Field[*string]
	Latitude                            *mapper.Field[*string]
	LatitudeNovo                        *mapper.Field[*string]
	Longitude                           *mapper.Field[*string]
	LongitudeNovo                       *mapper.Field[*string]
	TipoLocalidade                      *mapper.Field[*string]
	Avalista1                           *mapper.Field[*int]
	Avalista2                           *mapper.Field[*int]
	TestemunhaAssinaturaDigital         *mapper.Field[*int]
	EmailAssinaturaDigital              *mapper.Field[*string]
	ContatoAssinaturaDigital            *mapper.Field[*string]
	DocumentPhoto                       *mapper.Field[*string]
	SelfiePhoto                         *mapper.Field[*string]
}

func NewContratoDoClienteContext(manager interfaces.ISelectManager) (*ContratoDoClienteContext, error) {
	model := &ContratoDoClienteModel{}
	context := basetable.NewContext(contratoDoClienteTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append cliente_contrato fields: %w", err)
	}

	result := &ContratoDoClienteContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize cliente_contrato fields: %w", err)
	}
	return result, nil
}
