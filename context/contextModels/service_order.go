package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const serviceOrderTable = "su_oss_chamado"

type ServiceOrderModel struct {
	Id                        *int    `json:"id"`
	IdAssunto                 int     `json:"id_assunto"`
	IdFilial                  int     `json:"id_filial"`
	Setor                     int     `json:"setor"`
	IdAtendente               string  `json:"id_atendente"`
	Tipo                      *string `json:"tipo"`
	IdTicket                  *int    `json:"id_ticket"`
	Protocolo                 *string `json:"protocolo"`
	DicaAssinaturaDigital     *string `json:"dica_assinatura_digital"`
	IdCliente                 *int    `json:"id_cliente"`
	IdEstrutura               *int    `json:"id_estrutura"`
	IdLogin                   *int    `json:"id_login"`
	IdContratoKit             *int    `json:"id_contrato_kit"`
	OrigemEndereco            string  `json:"origem_endereco"`
	OrigemEnderecoEstrutura   *string `json:"origem_endereco_estrutura"`
	Latitude                  *string `json:"latitude"`
	Longitude                 *string `json:"longitude"`
	StatusConexao             *string `json:"status_conexao"`
	Prioridade                string  `json:"prioridade"`
	MelhorHorarioAgenda       *string `json:"melhor_horario_agenda"`
	IdTecnico                 *int    `json:"id_tecnico"`
	Mensagem                  *string `json:"mensagem"`
	IdReceber                 *string `json:"id_receber"`
	Idx                       *string `json:"idx"`
	StatusPesquisaSatisfacao  *string `json:"status_pesquisa_satisfacao"`
	Status                    string  `json:"status"`
	HabilitaAssinaturaCliente *string `json:"habilita_assinatura_cliente"`
	StatusAssinatura          *string `json:"status_assinatura"`
	GeraComissao              *string `json:"gera_comissao"`
	Liberado                  *string `json:"liberado"`
	Impresso                  *string `json:"impresso"`
	Preview                   *string `json:"preview"`
	IdWflParamOs              *string `json:"id_wfl_param_os"`
	IdWflTarefa               *string `json:"id_wfl_tarefa"`
	IdSuDiagnostico           *int    `json:"id_su_diagnostico"`
	RegiaoManutencao          *string `json:"regiao_manutencao"`
	OrigemCadastro            *string `json:"origem_cadastro"`
	OrigemChangeEndereco      *string `json:"origem_change_endereco"`
	StatusSla                 *string `json:"status_sla"`
	UltimaAtualizacao         *string `json:"ultima_atualizacao"`
	IdsLoginRegiaoManutencao  *string `json:"ids_login_regiao_manutencao"`
	OrigemOsAberta            *string `json:"origem_os_aberta"`
	IdCidade                  *int    `json:"id_cidade"`
	Bairro                    *string `json:"bairro"`
	Endereco                  *string `json:"endereco"`
	Complemento               *string `json:"complemento"`
	Referencia                *string `json:"referencia"`
	IdCondominio              *int    `json:"id_condominio"`
	Bloco                     *string `json:"bloco"`
	Apartamento               *string `json:"apartamento"`
	DataAbertura              *string `json:"data_abertura"`
	DataInicio                *string `json:"data_inicio"`
	DataHoraAnalise           *string `json:"data_hora_analise"`
	DataAgenda                *string `json:"data_agenda"`
	DataAgendaFinal           *string `json:"data_agenda_final"`
	DataHoraEncaminhado       *string `json:"data_hora_encaminhado"`
	DataHoraAssumido          *string `json:"data_hora_assumido"`
	DataHoraExecucao          *string `json:"data_hora_execucao"`
	DataFinal                 *string `json:"data_final"`
	DataFechamento            *string `json:"data_fechamento"`
	DataPrazoLimite           *string `json:"data_prazo_limite"`
	DataReservada             *string `json:"data_reservada"`
	DataReagendar             *string `json:"data_reagendar"`
	DataPrevFinal             *string `json:"data_prev_final"`
	MensagemResposta          *string `json:"mensagem_resposta"`
	JustificativaSlaAtrasado  *string `json:"justificativa_sla_atrasado"`
	ValorTotal                *string `json:"valor_total"`
	ValorOutrasDespesas       *string `json:"valor_outras_despesas"`
	ValorUnitComissao         *string `json:"valor_unit_comissao"`
	ValorTotalComissao        *string `json:"valor_total_comissao"`
}

type ServiceOrderContext struct {
	*basetable.Context[ServiceOrderModel]
	Id                        *mapper.Field[*int]
	IdAssunto                 *mapper.Field[int]
	IdFilial                  *mapper.Field[int]
	Setor                     *mapper.Field[int]
	IdAtendente               *mapper.Field[string]
	Tipo                      *mapper.Field[*string]
	IdTicket                  *mapper.Field[*int]
	Protocolo                 *mapper.Field[*string]
	DicaAssinaturaDigital     *mapper.Field[*string]
	IdCliente                 *mapper.Field[*int]
	IdEstrutura               *mapper.Field[*int]
	IdLogin                   *mapper.Field[*int]
	IdContratoKit             *mapper.Field[*int]
	OrigemEndereco            *mapper.Field[string]
	OrigemEnderecoEstrutura   *mapper.Field[*string]
	Latitude                  *mapper.Field[*string]
	Longitude                 *mapper.Field[*string]
	StatusConexao             *mapper.Field[*string]
	Prioridade                *mapper.Field[string]
	MelhorHorarioAgenda       *mapper.Field[*string]
	IdTecnico                 *mapper.Field[*int]
	Mensagem                  *mapper.Field[*string]
	IdReceber                 *mapper.Field[*string]
	Idx                       *mapper.Field[*string]
	StatusPesquisaSatisfacao  *mapper.Field[*string]
	Status                    *mapper.Field[string]
	HabilitaAssinaturaCliente *mapper.Field[*string]
	StatusAssinatura          *mapper.Field[*string]
	GeraComissao              *mapper.Field[*string]
	Liberado                  *mapper.Field[*string]
	Impresso                  *mapper.Field[*string]
	Preview                   *mapper.Field[*string]
	IdWflParamOs              *mapper.Field[*string]
	IdWflTarefa               *mapper.Field[*string]
	IdSuDiagnostico           *mapper.Field[*int]
	RegiaoManutencao          *mapper.Field[*string]
	OrigemCadastro            *mapper.Field[*string]
	OrigemChangeEndereco      *mapper.Field[*string]
	StatusSla                 *mapper.Field[*string]
	UltimaAtualizacao         *mapper.Field[*string]
	IdsLoginRegiaoManutencao  *mapper.Field[*string]
	OrigemOsAberta            *mapper.Field[*string]
	IdCidade                  *mapper.Field[*int]
	Bairro                    *mapper.Field[*string]
	Endereco                  *mapper.Field[*string]
	Complemento               *mapper.Field[*string]
	Referencia                *mapper.Field[*string]
	IdCondominio              *mapper.Field[*int]
	Bloco                     *mapper.Field[*string]
	Apartamento               *mapper.Field[*string]
	DataAbertura              *mapper.Field[*string]
	DataInicio                *mapper.Field[*string]
	DataHoraAnalise           *mapper.Field[*string]
	DataAgenda                *mapper.Field[*string]
	DataAgendaFinal           *mapper.Field[*string]
	DataHoraEncaminhado       *mapper.Field[*string]
	DataHoraAssumido          *mapper.Field[*string]
	DataHoraExecucao          *mapper.Field[*string]
	DataFinal                 *mapper.Field[*string]
	DataFechamento            *mapper.Field[*string]
	DataPrazoLimite           *mapper.Field[*string]
	DataReservada             *mapper.Field[*string]
	DataReagendar             *mapper.Field[*string]
	DataPrevFinal             *mapper.Field[*string]
	MensagemResposta          *mapper.Field[*string]
	JustificativaSlaAtrasado  *mapper.Field[*string]
	ValorTotal                *mapper.Field[*string]
	ValorOutrasDespesas       *mapper.Field[*string]
	ValorUnitComissao         *mapper.Field[*string]
	ValorTotalComissao        *mapper.Field[*string]
}

func NewServiceOrderContext(manager interfaces.ISelectManager) (*ServiceOrderContext, error) {
	model := &ServiceOrderModel{}
	context := basetable.NewContext(serviceOrderTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append su_oss_chamado fields: %w", err)
	}

	result := &ServiceOrderContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize su_oss_chamado fields: %w", err)
	}
	return result, nil
}
