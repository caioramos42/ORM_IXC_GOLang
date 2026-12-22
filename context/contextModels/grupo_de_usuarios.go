package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const grupoDeUsuariosTable = "usuarios_grupo"

type GrupoDeUsuariosModel struct {
	Grupo                                   string  `json:"grupo"`
	Redes                                   string  `json:"redes"`
	PermissaoTipo                           string  `json:"permissao_tipo"`
	PermissaoBtForm                         string  `json:"permissao_bt_form"`
	PermissaoCampoForm                      string  `json:"permissao_campo_form"`
	PoermissaoBtGrid                        string  `json:"poermissao_bt_grid"`
	Id                                      *int    `json:"id"`
	TipoAlcada                              *string `json:"tipo_alcada"`
	Descricao                               *string `json:"descricao"`
	Ativo                                   *string `json:"ativo"`
	CampoDicaInativarGrupo                  *string `json:"campo_dica_inativar_grupo"`
	EnableTotpGroup                         *string `json:"enable_totp_group"`
	FieldsetTfaGrupo                        *string `json:"fieldset_tfa_grupo"`
	Horarios                                *string `json:"horarios"`
	FiltrarFiliais                          *string `json:"filtrar_filiais"`
	FiltraGridFilial                        *string `json:"filtra_grid_filial"`
	FiberdocsFiltroFilial                   *string `json:"fiberdocs_filtro_filial"`
	FiltrarRequisicaoMaterial               *string `json:"filtrar_requisicao_material"`
	FiltrarTransferenciaMaterialConfirmacao *string `json:"filtrar_transferencia_material_confirmacao"`
	FiltrarGridOsCliente                    *string `json:"filtrar_grid_os_cliente"`
	ExportaXls                              *string `json:"exporta_xls"`
	PermiteAtualizar                        *string `json:"permite_atualizar"`
	PermiteChamarSuporte                    *string `json:"permite_chamar_suporte"`
	PermiteAlteracaoDataBaseGrupo           *string `json:"permite_alteracao_data_base_grupo"`
	VisualizarAuditoria                     *string `json:"visualizar_auditoria"`
	HabilitarBarraPesquisa                  *string `json:"habilitar_barra_pesquisa"`
	PermiteListarCaixas                     *string `json:"permite_listar_caixas"`
	AcessoUpvotyIxc                         *string `json:"acesso_upvoty_ixc"`
	ExpirePassword                          *string `json:"expire_password"`
	ExpirePasswordDays                      *string `json:"expire_password_days"`
	TempoLimiteSessaoMinutos                *string `json:"tempo_limite_sessao_minutos"`
	Retrospectiva                           *string `json:"retrospectiva"`
	VisualizarRetro                         *string `json:"visualizar_retro"`
	PermissaoRetrospectiva                  *string `json:"permissao_retrospectiva"`
	DicaUsuarios                            *string `json:"dica_usuarios"`
	AcessoQuerybuilder                      *string `json:"acesso_querybuilder"`
	VisualizarVisoesQuerybuilder            *string `json:"visualizar_visoes_querybuilder"`
	AcessoAvancadoQuerybuilder              *string `json:"acesso_avancado_querybuilder"`
	DashboardPadrao                         *string `json:"dashboard_padrao"`
	DashPrincipal                           *string `json:"dash_principal"`
	DashContratos                           *string `json:"dash_contratos"`
	DashCobrancas                           *string `json:"dash_cobrancas"`
	DashFinanceiro                          *string `json:"dash_financeiro"`
	DashContasAReceber                      *string `json:"dash_contas_a_receber"`
	DashContasAPagar                        *string `json:"dash_contas_a_pagar"`
	DashClienteChave                        *string `json:"dash_cliente_chave"`
	DashAcessos                             *string `json:"dash_acessos"`
	DashAtendimento                         *string `json:"dash_atendimento"`
	DashOrdemServico                        *string `json:"dash_ordem_servico"`
	DashOrdemServicoUser                    *string `json:"dash_ordem_servico_user"`
	DashCrm                                 *string `json:"dash_crm"`
	DashCrmPessoaFisica                     *string `json:"dash_crm_pessoa_fisica"`
	DashCrmCorporativo                      *string `json:"dash_crm_corporativo"`
	DashCrmUser                             *string `json:"dash_crm_user"`
	DashNegociacoes                         *string `json:"dash_negociacoes"`
	DashServerinfo                          *string `json:"dash_serverinfo"`
	DashRadius                              *string `json:"dash_radius"`
	DashMonitoramentoFibra                  *string `json:"dash_monitoramento_fibra"`
	DashFaturas                             *string `json:"dash_faturas"`
}

type GrupoDeUsuariosContext struct {
	*basetable.Context[GrupoDeUsuariosModel]
	Grupo                                   *mapper.Field[string]
	Redes                                   *mapper.Field[string]
	PermissaoTipo                           *mapper.Field[string]
	PermissaoBtForm                         *mapper.Field[string]
	PermissaoCampoForm                      *mapper.Field[string]
	PoermissaoBtGrid                        *mapper.Field[string]
	Id                                      *mapper.Field[*int]
	TipoAlcada                              *mapper.Field[*string]
	Descricao                               *mapper.Field[*string]
	Ativo                                   *mapper.Field[*string]
	CampoDicaInativarGrupo                  *mapper.Field[*string]
	EnableTotpGroup                         *mapper.Field[*string]
	FieldsetTfaGrupo                        *mapper.Field[*string]
	Horarios                                *mapper.Field[*string]
	FiltrarFiliais                          *mapper.Field[*string]
	FiltraGridFilial                        *mapper.Field[*string]
	FiberdocsFiltroFilial                   *mapper.Field[*string]
	FiltrarRequisicaoMaterial               *mapper.Field[*string]
	FiltrarTransferenciaMaterialConfirmacao *mapper.Field[*string]
	FiltrarGridOsCliente                    *mapper.Field[*string]
	ExportaXls                              *mapper.Field[*string]
	PermiteAtualizar                        *mapper.Field[*string]
	PermiteChamarSuporte                    *mapper.Field[*string]
	PermiteAlteracaoDataBaseGrupo           *mapper.Field[*string]
	VisualizarAuditoria                     *mapper.Field[*string]
	HabilitarBarraPesquisa                  *mapper.Field[*string]
	PermiteListarCaixas                     *mapper.Field[*string]
	AcessoUpvotyIxc                         *mapper.Field[*string]
	ExpirePassword                          *mapper.Field[*string]
	ExpirePasswordDays                      *mapper.Field[*string]
	TempoLimiteSessaoMinutos                *mapper.Field[*string]
	Retrospectiva                           *mapper.Field[*string]
	VisualizarRetro                         *mapper.Field[*string]
	PermissaoRetrospectiva                  *mapper.Field[*string]
	DicaUsuarios                            *mapper.Field[*string]
	AcessoQuerybuilder                      *mapper.Field[*string]
	VisualizarVisoesQuerybuilder            *mapper.Field[*string]
	AcessoAvancadoQuerybuilder              *mapper.Field[*string]
	DashboardPadrao                         *mapper.Field[*string]
	DashPrincipal                           *mapper.Field[*string]
	DashContratos                           *mapper.Field[*string]
	DashCobrancas                           *mapper.Field[*string]
	DashFinanceiro                          *mapper.Field[*string]
	DashContasAReceber                      *mapper.Field[*string]
	DashContasAPagar                        *mapper.Field[*string]
	DashClienteChave                        *mapper.Field[*string]
	DashAcessos                             *mapper.Field[*string]
	DashAtendimento                         *mapper.Field[*string]
	DashOrdemServico                        *mapper.Field[*string]
	DashOrdemServicoUser                    *mapper.Field[*string]
	DashCrm                                 *mapper.Field[*string]
	DashCrmPessoaFisica                     *mapper.Field[*string]
	DashCrmCorporativo                      *mapper.Field[*string]
	DashCrmUser                             *mapper.Field[*string]
	DashNegociacoes                         *mapper.Field[*string]
	DashServerinfo                          *mapper.Field[*string]
	DashRadius                              *mapper.Field[*string]
	DashMonitoramentoFibra                  *mapper.Field[*string]
	DashFaturas                             *mapper.Field[*string]
}

func NewGrupoDeUsuariosContext(manager interfaces.ISelectManager) (*GrupoDeUsuariosContext, error) {
	model := &GrupoDeUsuariosModel{}
	context := basetable.NewContext(grupoDeUsuariosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append usuarios_grupo fields: %w", err)
	}

	result := &GrupoDeUsuariosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize usuarios_grupo fields: %w", err)
	}
	return result, nil
}
