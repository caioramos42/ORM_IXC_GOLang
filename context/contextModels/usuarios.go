package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const usuariosTable = "usuarios"

type UsuariosModel struct {
	IdGrupo                           int     `json:"id_grupo"`
	Nome                              string  `json:"nome"`
	Email                             string  `json:"email"`
	Senha                             string  `json:"senha"`
	TipoAcesso                        string  `json:"tipo_acesso"`
	Scheme                            string  `json:"scheme"`
	Language                          string  `json:"language"`
	RecebimentosDiaAtual              string  `json:"recebimentos_dia_atual"`
	PagamentosDiaAtual                string  `json:"pagamentos_dia_atual"`
	LancamentosDiaAtual               string  `json:"lancamentos_dia_atual"`
	DescParcAtraso                    string  `json:"desc_parc_atraso"`
	FiltraColaboradorQuadroKanban     string  `json:"filtra_colaborador_quadro_kanban"`
	Id                                *int    `json:"id"`
	TipoAlcada                        *string `json:"tipo_alcada"`
	Status                            *string `json:"status"`
	FieldsetUserGroupInactive         *string `json:"fieldset_user_group_inactive"`
	Template                          *string `json:"template"`
	Funcionario                       *int    `json:"funcionario"`
	DicaColaborador                   *string `json:"dica_colaborador"`
	Imagem                            *string `json:"imagem"`
	DicaImagem                        *string `json:"dica_imagem"`
	AcessoWebservice                  *string `json:"acesso_webservice"`
	AcessoToken                       *string `json:"acesso_token"`
	UserCallcenter                    *string `json:"user_callcenter"`
	Callcenter                        *string `json:"callcenter"`
	AlterPasswdDate                   *string `json:"alter_passwd_date"`
	CaixaFnReceber                    *int    `json:"caixa_fn_receber"`
	IdCaixa                           *string `json:"id_caixa"`
	VendedorPadrao                    *int    `json:"vendedor_padrao"`
	FiltrarPlanoVendaFilialContrato   *string `json:"filtrar_plano_venda_filial_contrato"`
	PermitirAlterarVersaoChaves       *string `json:"permitir_alterar_versao_chaves"`
	DescMaxRecebimento                *string `json:"desc_max_recebimento"`
	DescMaxMonetario                  *string `json:"desc_max_monetario"`
	DescMaxVenda                      *string `json:"desc_max_venda"`
	DescMaxRenegociacao               *string `json:"desc_max_renegociacao"`
	PermiteAlterarComunicacaoFnApagar *string `json:"permite_alterar_comunicacao_fn_apagar"`
	FiltraDepartamentoTicket          *string `json:"filtra_departamento_ticket"`
	FiltraFuncionarioTicket           *string `json:"filtra_funcionario_ticket"`
	MostrarTicketSemFuncionario       *string `json:"mostrar_ticket_sem_funcionario"`
	FiltraSetor                       *string `json:"filtra_setor"`
	FiltraFuncionario                 *string `json:"filtra_funcionario"`
	MostrarOsSemFuncionario           *string `json:"mostrar_os_sem_funcionario"`
	InmapFiltraVendedor               *string `json:"inmap_filtra_vendedor"`
	DicaFiltraResponsavel             *string `json:"dica_filtra_responsavel"`
	CrmFiltraVendedor                 *string `json:"crm_filtra_vendedor"`
	AdministradorKanban               *string `json:"administrador_kanban"`
	EnviarMonitoramentoHost           *string `json:"enviar_monitoramento_host"`
	EnviarNotificacaoBackup           *string `json:"enviar_notificacao_backup"`
	PermiteInutilizarPatrimonio       *string `json:"permite_inutilizar_patrimonio"`
	PermiteVerDiferenca               *string `json:"permite_ver_diferenca"`
}

type UsuariosContext struct {
	*basetable.Context[UsuariosModel]
	IdGrupo                           *mapper.Field[int]
	Nome                              *mapper.Field[string]
	Email                             *mapper.Field[string]
	Senha                             *mapper.Field[string]
	TipoAcesso                        *mapper.Field[string]
	Scheme                            *mapper.Field[string]
	Language                          *mapper.Field[string]
	RecebimentosDiaAtual              *mapper.Field[string]
	PagamentosDiaAtual                *mapper.Field[string]
	LancamentosDiaAtual               *mapper.Field[string]
	DescParcAtraso                    *mapper.Field[string]
	FiltraColaboradorQuadroKanban     *mapper.Field[string]
	Id                                *mapper.Field[*int]
	TipoAlcada                        *mapper.Field[*string]
	Status                            *mapper.Field[*string]
	FieldsetUserGroupInactive         *mapper.Field[*string]
	Template                          *mapper.Field[*string]
	Funcionario                       *mapper.Field[*int]
	DicaColaborador                   *mapper.Field[*string]
	Imagem                            *mapper.Field[*string]
	DicaImagem                        *mapper.Field[*string]
	AcessoWebservice                  *mapper.Field[*string]
	AcessoToken                       *mapper.Field[*string]
	UserCallcenter                    *mapper.Field[*string]
	Callcenter                        *mapper.Field[*string]
	AlterPasswdDate                   *mapper.Field[*string]
	CaixaFnReceber                    *mapper.Field[*int]
	IdCaixa                           *mapper.Field[*string]
	VendedorPadrao                    *mapper.Field[*int]
	FiltrarPlanoVendaFilialContrato   *mapper.Field[*string]
	PermitirAlterarVersaoChaves       *mapper.Field[*string]
	DescMaxRecebimento                *mapper.Field[*string]
	DescMaxMonetario                  *mapper.Field[*string]
	DescMaxVenda                      *mapper.Field[*string]
	DescMaxRenegociacao               *mapper.Field[*string]
	PermiteAlterarComunicacaoFnApagar *mapper.Field[*string]
	FiltraDepartamentoTicket          *mapper.Field[*string]
	FiltraFuncionarioTicket           *mapper.Field[*string]
	MostrarTicketSemFuncionario       *mapper.Field[*string]
	FiltraSetor                       *mapper.Field[*string]
	FiltraFuncionario                 *mapper.Field[*string]
	MostrarOsSemFuncionario           *mapper.Field[*string]
	InmapFiltraVendedor               *mapper.Field[*string]
	DicaFiltraResponsavel             *mapper.Field[*string]
	CrmFiltraVendedor                 *mapper.Field[*string]
	AdministradorKanban               *mapper.Field[*string]
	EnviarMonitoramentoHost           *mapper.Field[*string]
	EnviarNotificacaoBackup           *mapper.Field[*string]
	PermiteInutilizarPatrimonio       *mapper.Field[*string]
	PermiteVerDiferenca               *mapper.Field[*string]
}

func NewUsuariosContext(manager interfaces.ISelectManager) (*UsuariosContext, error) {
	model := &UsuariosModel{}
	context := basetable.NewContext(usuariosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append usuarios fields: %w", err)
	}

	result := &UsuariosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize usuarios fields: %w", err)
	}
	return result, nil
}
