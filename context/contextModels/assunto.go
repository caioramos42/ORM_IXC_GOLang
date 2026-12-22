package contextmodels

import (
	"fmt"
	assuntoEnums "github.com/caioramos42/ORM_IXC_GOLang/enums/assunto"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const assuntoTable = "su_oss_assunto"

type Assunto struct {
	Id                                             int                                                         `json:"id"`
	Ativo                                          assuntoEnums.AtivoEnum                                      `json:"ativo"`
	Assunt                                         string                                                      `json:"assunto"`
	Tipo_comissao                                  assuntoEnums.TipoComissaoEnum                               `json:"tipo_comissao"`
	Considerar_sla                                 assuntoEnums.ConsiderarSlaEnum                              `json:"considerar_sla"`
	Metas_horas_abertura_ticket                    string                                                      `json:"metas_horas_abertura_ticket"`
	Tipo                                           assuntoEnums.TipoEnum                                       `json:"tipo"`
	Finalidade                                     assuntoEnums.FinalidadeEnum                                 `json:"finalidade"`
	Endereco_padrao                                assuntoEnums.EnderecoPadraoEnum                             `json:"endereco_padrao"`
	Mostra_hotsite                                 assuntoEnums.MostraHotsiteEnum                              `json:"mostra_hotsite"`
	Cor_marcador                                   string                                                      `json:"cor_marcador"`
	Dica_campo_cor_agenda                          string                                                      `json:"dica_campo_cor_agenda"`
	Prioridade_padrao                              assuntoEnums.PrioridadePadraoEnum                           `json:"prioridade_padrao"`
	Contrato_obrigatorio                           assuntoEnums.ContratoObrigatorioEnum                        `json:"contrato_obrigatorio"`
	Login_obrigatorio                              assuntoEnums.LoginObrigatorioEnum                           `json:"login_obrigatorio"`
	Dica_login_obrigatorio                         string                                                      `json:"dica_login_obrigatorio"`
	Card_data_reservada                            assuntoEnums.CardDataReservadaEnum                          `json:"card_data_reservada"`
	Obrigar_processo_atendimento                   assuntoEnums.ObrigarProcessoAtendimentoEnum                 `json:"obrigar_processo_atendimento"`
	Obrigar_preenchimento_canal_atendimento        assuntoEnums.ObrigarPreenchimentoCanalAtendimentoEnum       `json:"obrigar_preenchimento_canal_atendimento"`
	Obrigatorio_status_complementar                assuntoEnums.ObrigatorioStatusComplementarEnum              `json:"obrigatorio_status_complementar"`
	Id_resposta_padrao                             int                                                         `json:"id_resposta_padrao"`
	Id_processo                                    int                                                         `json:"id_processo"`
	Ultima_atualizacao                             string                                                      `json:"ultima_atualizacao"`
	Layout_impressao                               assuntoEnums.LayoutImpressaoEnum                            `json:"layout_impressao"`
	Imprimir_prod_serv                             string                                                      `json:"imprimir_prod_serv"`
	Numero_de_vias                                 string                                                      `json:"numero_de_vias"`
	Su_oss_modelo_impressao                        string                                                      `json:"su_oss_modelo_impressao"`
	Modelo_email                                   string                                                      `json:"modelo_email"`
	Habilita_assinatura_cliente                    assuntoEnums.HabilitaAssinaturaClienteEnum                  `json:"habilita_assinatura_cliente"`
	Fieldset_habilita_assinatura_cliente           string                                                      `json:"fieldset_habilita_assinatura_cliente"`
	Integracao_assinatura_digital                  assuntoEnums.IntegracaoAssinaturaDigitalEnum                `json:"Integracao_assinatura_digital"`
	Dica_assinatura_digital                        string                                                      `json:"dica_assinatura_digital"`
	Permite_abrir_cliente_atraso                   assuntoEnums.PermiteAbrirClienteAtrasoEnum                  `json:"permite_abrir_cliente_atraso"`
	Validar_choque_horarios_agendamento_os         assuntoEnums.ValidarChoqueHorariosAgendamentoOSEnum         `json:"validar_choque_horarios_agendamento_os"`
	Setor_su_oss_chamado                           int                                                         `json:"setor_su_oss_chamado"`
	Descricao                                      string                                                      `json:"descricao"`
	Exige_fotos_finalizacao_os                     assuntoEnums.ExigeFotosFinalizacaoOSEnum                    `json:"exige_fotos_finalizacao_os"`
	Quantidade_fotos_finalizacao_os                int                                                         `json:"quantidade_fotos_finalizacao_os"`
	Exige_comodato_finalizar_os                    assuntoEnums.ExigeComodatoFinalizarOSEnum                   `json:"exige_comodato_finalizar_os"`
	Quantidade_equipamentos                        int                                                         `json:"quantidade_equipamentos"`
	Exige_produto_finalizar_os                     assuntoEnums.ExigeProdutoFinalizarOSEnum                    `json:"exige_produto_finalizar_os"`
	Quantidade_produtos                            string                                                      `json:"quantidade_produtos"`
	Diagnostico_obrigatorio_finalizacao_os         assuntoEnums.DiagnosticoObrigatorioFinalizacaoOSEnum        `json:"diagnostico_obrigatorio_finalizacao_os"`
	Localizacao_obrigatoria_cliente_finalizacao_os assuntoEnums.LocalizacaoObrigatoriaClienteFinalizacaoOSEnum `json:"localizacao_obrigatoria_cliente_finalizacao_os"`
	Localizacao_obrigatoria_login_finalizacao_os   assuntoEnums.LocalizacaoObrigatoriaLoginFinalizacaoOSEnum   `json:"localizacao_obrigatoria_login_finalizacao_os"`
	Id_resposta_padrao_finalizacao                 int                                                         `json:"id_resposta_padrao_finalizacao"`
	Fat_somente_finalizada                         assuntoEnums.FatSomenteFinalizadaEnum                       `json:"fat_somente_finalizada"`
	Id_vendedor_faturamento                        int                                                         `json:"id_vendedor_faturamento"`
	Id_tipo_doc_comodato                           int                                                         `json:"id_tipo_doc_comodato"`
	Id_tipo_doc_pedido                             int                                                         `json:"id_tipo_doc_pedido"`
	Id_cond_pag_produto                            int                                                         `json:"id_cond_pag_produto"`
	Id_tipo_doc_servico                            int                                                         `json:"id_tipo_doc_servico"`
	Id_cond_pag_servico                            int                                                         `json:"id_cond_pag_servico"`
	Id_tipo_doc_patrimonio_venda                   int                                                         `json:"id_tipo_doc_patrimonio_venda"`
	Id_cond_pag_patrimonio_venda                   int                                                         `json:"id_cond_pag_patrimonio_venda"`
	Dicagerar_pedido_os                            string                                                      `json:"dicagerarpedidoos"`
	Equipe_obrigatoria_finalizacao_os              assuntoEnums.EquipeObrigatoriaFinalizacaoOSEnum             `json:"equipe_obrigatoria_finalizacao_os"`
	Valor_comissao                                 string                                                      `json:"valor_comissao"`
	Tipo_cobranca                                  string                                                      `json:"tipo_cobranca"`
	Id_oss_kit                                     string                                                      `json:"id_oss_kit"`
	Horario_tempo_assunto                          string                                                      `json:"horario_tempo_assunto"`
	Formato_endereco                               string                                                      `json:"formato_endereco"`
	Sla_apenas_dias_uteis                          assuntoEnums.SlaApenasDiasUteisEnum                         `json:"sla_apenas_dias_uteis"`
	Meta_horas_abertura                            string                                                      `json:"meta_horas_abertura"`
	Meta_horas_agendamento                         string                                                      `json:"meta_horas_agendamento"`
	Wiz_comodato                                   assuntoEnums.WizComodatoEnum                                `json:"wiz_comodato"`
	Wiz_produtos                                   assuntoEnums.WizProdutosEnum                                `json:"wiz_produtos"`
	Wiz_mensalidade                                assuntoEnums.WizMensalidadeEnum                             `json:"wiz_mensalidade"`
	Wiz_autorizar_ONU                              assuntoEnums.WizAutorizarONUEnum                            `json:"wiz_autorizar_ONU"`
	Wiz_localizacao                                assuntoEnums.WizLocalizacaoEnum                             `json:"wiz_localizacao"`
	Wiz_arquivos                                   assuntoEnums.WizArquivosEnum                                `json:"wiz_arquivos"`
	Wiz_resumo_os                                  assuntoEnums.WizResumoOSEnum                                `json:"wiz_resumo_os"`
	Wiz_servico                                    assuntoEnums.WizServicoEnum                                 `json:"wiz_servico"`
	Dica_mostra_abas_wizard                        string                                                      `json:"dicamostraabaswizard"`
	Wiz_assinatura_obrig                           string                                                      `json:"wiz_assinatura_obrig"`
	Fieldset_wiz_assinatura_obrig                  string                                                      `json:"fieldset_wiz_assinatura_obrig"`
	Habilitar_mini_projeto                         string                                                      `json:"habilitar_mini_projeto"`
	Mesclar_mini_projetos_ao_finalizar_os          string                                                      `json:"mesclar_mini_projetos_ao_finalizar_os"`
	Mostrar_no_service                             assuntoEnums.MostrarNoServiceEnum                           `json:"mostrar_no_service"`
	Conceder_desconto_login_regiao_manutencao      assuntoEnums.ConcederDescontoLoginRegiaoManutencaoEnum      `json:"conceder_desconto_login_regiao_manutencao"`
	Service_mobile_max_parc_adic_serv              string                                                      `json:"service_mobile_max_parc_adic_serv"`
	Id_checklist                                   int                                                         `json:"id_checklist"`
	Id_feedback                                    int                                                         `json:"id_feedback"`
	Mostrar_checklist_analise_risco                assuntoEnums.MostrarChecklistAnaliseRiscoEnum               `json:"mostrar_checklist_analise_risco"`
	Id_questionario_analise_risco                  int                                                         `json:"id_questionario_analise_risco"`
	Msg_regiao_manutencao                          string                                                      `json:"msg_regiao_manutencao"`
	Dica_cor_aba_assunto                           string                                                      `json:"dicacorabaassunto"`
	Wiz_service_mobile_adicionais                  assuntoEnums.WizServiceMobileAdicionaisEnum                 `json:"wiz_service_mobile_adicionais"`
	Wiz_service_mobile_onu                         assuntoEnums.WizServiceMobileONUEnum                        `json:"wiz_service_mobile_onu"`
	Wiz_service_mobile_config_dispositivo          assuntoEnums.WizServiceMobileConfigDispositivoEnum          `json:"wiz_service_mobile_config_dispositivo"`
	Wiz_service_mobile_loc                         assuntoEnums.WizServiceMobileLocEnum                        `json:"wiz_service_mobile_loc"`
	Wiz_service_mobile_anexos                      assuntoEnums.WizServiceMobileAnexosEnum                     `json:"wiz_service_mobile_anexos"`
	Wiz_service_mobile_checklist                   assuntoEnums.WizServiceMobileChecklistEnum                  `json:"wiz_service_mobile_checklist"`
	Wiz_service_mobile_enviar_sms_deslocamento     assuntoEnums.WizServiceMobileEnviarSMSDeslocamentoEnum      `json:"wiz_service_mobile_enviar_sms_deslocamento"`
	Id_sms_deslocamento                            int                                                         `json:"id_sms_deslocamento"`
	Id_msg_omnichannel_deslocamento                int                                                         `json:"id_msg_omnichannel_deslocamento"`
}

type AssuntoContext struct {
	*basetable.Context[Assunto]
	Id                                             *mapper.Field[int]
	Ativo                                          *mapper.Field[assuntoEnums.AtivoEnum]
	Assunt                                         *mapper.Field[string]
	Tipo_comissao                                  *mapper.Field[assuntoEnums.TipoComissaoEnum]
	Considerar_sla                                 *mapper.Field[assuntoEnums.ConsiderarSlaEnum]
	Metas_horas_abertura_ticket                    *mapper.Field[string]
	Tipo                                           *mapper.Field[assuntoEnums.TipoEnum]
	Finalidade                                     *mapper.Field[assuntoEnums.FinalidadeEnum]
	Endereco_padrao                                *mapper.Field[assuntoEnums.EnderecoPadraoEnum]
	Mostra_hotsite                                 *mapper.Field[assuntoEnums.MostraHotsiteEnum]
	Cor_marcador                                   *mapper.Field[string]
	Dica_campo_cor_agenda                          *mapper.Field[string]
	Prioridade_padrao                              *mapper.Field[assuntoEnums.PrioridadePadraoEnum]
	Contrato_obrigatorio                           *mapper.Field[assuntoEnums.ContratoObrigatorioEnum]
	Login_obrigatorio                              *mapper.Field[assuntoEnums.LoginObrigatorioEnum]
	Dica_login_obrigatorio                         *mapper.Field[string]
	Card_data_reservada                            *mapper.Field[assuntoEnums.CardDataReservadaEnum]
	Obrigar_processo_atendimento                   *mapper.Field[assuntoEnums.ObrigarProcessoAtendimentoEnum]
	Obrigar_preenchimento_canal_atendimento        *mapper.Field[assuntoEnums.ObrigarPreenchimentoCanalAtendimentoEnum]
	Obrigatorio_status_complementar                *mapper.Field[assuntoEnums.ObrigatorioStatusComplementarEnum]
	Id_resposta_padrao                             *mapper.Field[int]
	Id_processo                                    *mapper.Field[int]
	Ultima_atualizacao                             *mapper.Field[string]
	Layout_impressao                               *mapper.Field[assuntoEnums.LayoutImpressaoEnum]
	Imprimir_prod_serv                             *mapper.Field[string]
	Numero_de_vias                                 *mapper.Field[string]
	Su_oss_modelo_impressao                        *mapper.Field[string]
	Modelo_email                                   *mapper.Field[string]
	Habilita_assinatura_cliente                    *mapper.Field[assuntoEnums.HabilitaAssinaturaClienteEnum]
	Fieldset_habilita_assinatura_cliente           *mapper.Field[string]
	Integracao_assinatura_digital                  *mapper.Field[assuntoEnums.IntegracaoAssinaturaDigitalEnum]
	Dica_assinatura_digital                        *mapper.Field[string]
	Permite_abrir_cliente_atraso                   *mapper.Field[assuntoEnums.PermiteAbrirClienteAtrasoEnum]
	Validar_choque_horarios_agendamento_os         *mapper.Field[assuntoEnums.ValidarChoqueHorariosAgendamentoOSEnum]
	Setor_su_oss_chamado                           *mapper.Field[int]
	Descricao                                      *mapper.Field[string]
	Exige_fotos_finalizacao_os                     *mapper.Field[assuntoEnums.ExigeFotosFinalizacaoOSEnum]
	Quantidade_fotos_finalizacao_os                *mapper.Field[int]
	Exige_comodato_finalizar_os                    *mapper.Field[assuntoEnums.ExigeComodatoFinalizarOSEnum]
	Quantidade_equipamentos                        *mapper.Field[int]
	Exige_produto_finalizar_os                     *mapper.Field[assuntoEnums.ExigeProdutoFinalizarOSEnum]
	Quantidade_produtos                            *mapper.Field[string]
	Diagnostico_obrigatorio_finalizacao_os         *mapper.Field[assuntoEnums.DiagnosticoObrigatorioFinalizacaoOSEnum]
	Localizacao_obrigatoria_cliente_finalizacao_os *mapper.Field[assuntoEnums.LocalizacaoObrigatoriaClienteFinalizacaoOSEnum]
	Localizacao_obrigatoria_login_finalizacao_os   *mapper.Field[assuntoEnums.LocalizacaoObrigatoriaLoginFinalizacaoOSEnum]
	Id_resposta_padrao_finalizacao                 *mapper.Field[int]
	Fat_somente_finalizada                         *mapper.Field[assuntoEnums.FatSomenteFinalizadaEnum]
	Id_vendedor_faturamento                        *mapper.Field[int]
	Id_tipo_doc_comodato                           *mapper.Field[int]
	Id_tipo_doc_pedido                             *mapper.Field[int]
	Id_cond_pag_produto                            *mapper.Field[int]
	Id_tipo_doc_servico                            *mapper.Field[int]
	Id_cond_pag_servico                            *mapper.Field[int]
	Id_tipo_doc_patrimonio_venda                   *mapper.Field[int]
	Id_cond_pag_patrimonio_venda                   *mapper.Field[int]
	Dicagerar_pedido_os                            *mapper.Field[string]
	Equipe_obrigatoria_finalizacao_os              *mapper.Field[assuntoEnums.EquipeObrigatoriaFinalizacaoOSEnum]
	Valor_comissao                                 *mapper.Field[string]
	Tipo_cobranca                                  *mapper.Field[string]
	Id_oss_kit                                     *mapper.Field[string]
	Horario_tempo_assunto                          *mapper.Field[string]
	Formato_endereco                               *mapper.Field[string]
	Sla_apenas_dias_uteis                          *mapper.Field[assuntoEnums.SlaApenasDiasUteisEnum]
	Meta_horas_abertura                            *mapper.Field[string]
	Meta_horas_agendamento                         *mapper.Field[string]
	Wiz_comodato                                   *mapper.Field[assuntoEnums.WizComodatoEnum]
	Wiz_produtos                                   *mapper.Field[assuntoEnums.WizProdutosEnum]
	Wiz_mensalidade                                *mapper.Field[assuntoEnums.WizMensalidadeEnum]
	Wiz_autorizar_ONU                              *mapper.Field[assuntoEnums.WizAutorizarONUEnum]
	Wiz_localizacao                                *mapper.Field[assuntoEnums.WizLocalizacaoEnum]
	Wiz_arquivos                                   *mapper.Field[assuntoEnums.WizArquivosEnum]
	Wiz_resumo_os                                  *mapper.Field[assuntoEnums.WizResumoOSEnum]
	Wiz_servico                                    *mapper.Field[assuntoEnums.WizServicoEnum]
	Dica_mostra_abas_wizard                        *mapper.Field[string]
	Wiz_assinatura_obrig                           *mapper.Field[string]
	Fieldset_wiz_assinatura_obrig                  *mapper.Field[string]
	Habilitar_mini_projeto                         *mapper.Field[string]
	Mesclar_mini_projetos_ao_finalizar_os          *mapper.Field[string]
	Mostrar_no_service                             *mapper.Field[assuntoEnums.MostrarNoServiceEnum]
	Conceder_desconto_login_regiao_manutencao      *mapper.Field[assuntoEnums.ConcederDescontoLoginRegiaoManutencaoEnum]
	Service_mobile_max_parc_adic_serv              *mapper.Field[string]
	Id_checklist                                   *mapper.Field[int]
	Id_feedback                                    *mapper.Field[int]
	Mostrar_checklist_analise_risco                *mapper.Field[assuntoEnums.MostrarChecklistAnaliseRiscoEnum]
	Id_questionario_analise_risco                  *mapper.Field[int]
	Msg_regiao_manutencao                          *mapper.Field[string]
	Dica_cor_aba_assunto                           *mapper.Field[string]
	Wiz_service_mobile_adicionais                  *mapper.Field[assuntoEnums.WizServiceMobileAdicionaisEnum]
	Wiz_service_mobile_onu                         *mapper.Field[assuntoEnums.WizServiceMobileONUEnum]
	Wiz_service_mobile_config_dispositivo          *mapper.Field[assuntoEnums.WizServiceMobileConfigDispositivoEnum]
	Wiz_service_mobile_loc                         *mapper.Field[assuntoEnums.WizServiceMobileLocEnum]
	Wiz_service_mobile_anexos                      *mapper.Field[assuntoEnums.WizServiceMobileAnexosEnum]
	Wiz_service_mobile_checklist                   *mapper.Field[assuntoEnums.WizServiceMobileChecklistEnum]
	Wiz_service_mobile_enviar_sms_deslocamento     *mapper.Field[assuntoEnums.WizServiceMobileEnviarSMSDeslocamentoEnum]
	Id_sms_deslocamento                            *mapper.Field[int]
	Id_msg_omnichannel_deslocamento                *mapper.Field[int]
}

func NewAssuntoContext(manager interfaces.ISelectManager) (*AssuntoContext, error) {
	model := &Assunto{}
	context := basetable.NewContext(
		assuntoTable,
		model,
		manager,
	)

	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append assunto fields: %w", err)
	}
	result := &AssuntoContext{
		Context: context,
	}

	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize assunto fields: %w", err)
	}
	return result, nil
}
