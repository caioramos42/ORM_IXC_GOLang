package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const atendimentoTable = "su_ticket"

type AtendimentoModel struct {
	Id                        *int    `json:"id"`
	Titulo                    string  `json:"titulo"`
	IdTicketSetor             int     `json:"id_ticket_setor"`
	Menssagem                 string  `json:"menssagem"`
	Tipo                      string  `json:"tipo"`
	IdEstrutura               *int    `json:"id_estrutura"`
	Protocolo                 *string `json:"protocolo"`
	IdCircuito                *int    `json:"id_circuito"`
	IdCliente                 *int    `json:"id_cliente"`
	IdLogin                   *int    `json:"id_login"`
	IdContrato                *int    `json:"id_contrato"`
	IdFilial                  *int    `json:"id_filial"`
	IdAssunto                 *int    `json:"id_assunto"`
	OrigemEndereco            *string `json:"origem_endereco"`
	OrigemEnderecoEstrutura   *string `json:"origem_endereco_estrutura"`
	Endereco                  *string `json:"endereco"`
	Latitude                  *string `json:"latitude"`
	Longitude                 *string `json:"longitude"`
	IdWflProcesso             *int    `json:"id_wfl_processo"`
	IdResponsavelTecnico      *int    `json:"id_responsavel_tecnico"`
	DataCriacao               *string `json:"data_criacao"`
	DataUltimaAlteracao       *string `json:"data_ultima_alteracao"`
	Prioridade                string  `json:"prioridade"`
	DataReservada             *string `json:"data_reservada"`
	MelhorHorarioReserva      *string `json:"melhor_horario_reserva"`
	IdTicketOrigem            *string `json:"id_ticket_origem"`
	IdUsuarios                *int    `json:"id_usuarios"`
	IdResposta                *int    `json:"id_resposta"`
	InteracaoPendente         *string `json:"interacao_pendente"`
	SuStatus                  string  `json:"su_status"`
	IdEventoStatusProcesso    *int    `json:"id_evento_status_processo"`
	IdCanalAtendimento        *int    `json:"id_canal_atendimento"`
	Status                    *string `json:"status"`
	MensagensNaoLidaCli       *string `json:"mensagens_nao_lida_cli"`
	MensagensNaoLidaSup       *string `json:"mensagens_nao_lida_sup"`
	Token                     *string `json:"token"`
	FinalizarAtendimento      *string `json:"finalizar_atendimento"`
	IdSuDiagnostico           *int    `json:"id_su_diagnostico"`
	StatusSla                 *string `json:"status_sla"`
	OrigemCadastro            *string `json:"origem_cadastro"`
	UpdatedUser               *string `json:"updated_user"`
	UltimaAtualizacao         *string `json:"ultima_atualizacao"`
	ClienteFone               *string `json:"cliente_fone"`
	ClienteTelefoneComercial  *string `json:"cliente_telefone_comercial"`
	ClienteIdOperadoraCelular *string `json:"cliente_id_operadora_celular"`
	ClienteTelefoneCelular    *string `json:"cliente_telefone_celular"`
	ClienteWhatsapp           *string `json:"cliente_whatsapp"`
	ClienteRamal              *string `json:"cliente_ramal"`
	ClienteEmail              *string `json:"cliente_email"`
	ClienteContato            *string `json:"cliente_contato"`
	ClienteWebsite            *string `json:"cliente_website"`
	ClienteSkype              *string `json:"cliente_skype"`
	ClienteFacebook           *string `json:"cliente_facebook"`
	AtualizarCliente          *string `json:"atualizar_cliente"`
	LatitudeCli               *string `json:"latitude_cli"`
	LongitudeCli              *string `json:"longitude_cli"`
	AtualizarLogin            *string `json:"atualizar_login"`
	LatitudeLogin             *string `json:"latitude_login"`
	LongitudeLogin            *string `json:"longitude_login"`
}

type AtendimentoContext struct {
	*basetable.Context[AtendimentoModel]
	Id                        *mapper.Field[*int]
	Titulo                    *mapper.Field[string]
	IdTicketSetor             *mapper.Field[int]
	Menssagem                 *mapper.Field[string]
	Tipo                      *mapper.Field[string]
	IdEstrutura               *mapper.Field[*int]
	Protocolo                 *mapper.Field[*string]
	IdCircuito                *mapper.Field[*int]
	IdCliente                 *mapper.Field[*int]
	IdLogin                   *mapper.Field[*int]
	IdContrato                *mapper.Field[*int]
	IdFilial                  *mapper.Field[*int]
	IdAssunto                 *mapper.Field[*int]
	OrigemEndereco            *mapper.Field[*string]
	OrigemEnderecoEstrutura   *mapper.Field[*string]
	Endereco                  *mapper.Field[*string]
	Latitude                  *mapper.Field[*string]
	Longitude                 *mapper.Field[*string]
	IdWflProcesso             *mapper.Field[*int]
	IdResponsavelTecnico      *mapper.Field[*int]
	DataCriacao               *mapper.Field[*string]
	DataUltimaAlteracao       *mapper.Field[*string]
	Prioridade                *mapper.Field[string]
	DataReservada             *mapper.Field[*string]
	MelhorHorarioReserva      *mapper.Field[*string]
	IdTicketOrigem            *mapper.Field[*string]
	IdUsuarios                *mapper.Field[*int]
	IdResposta                *mapper.Field[*int]
	InteracaoPendente         *mapper.Field[*string]
	SuStatus                  *mapper.Field[string]
	IdEventoStatusProcesso    *mapper.Field[*int]
	IdCanalAtendimento        *mapper.Field[*int]
	Status                    *mapper.Field[*string]
	MensagensNaoLidaCli       *mapper.Field[*string]
	MensagensNaoLidaSup       *mapper.Field[*string]
	Token                     *mapper.Field[*string]
	FinalizarAtendimento      *mapper.Field[*string]
	IdSuDiagnostico           *mapper.Field[*int]
	StatusSla                 *mapper.Field[*string]
	OrigemCadastro            *mapper.Field[*string]
	UpdatedUser               *mapper.Field[*string]
	UltimaAtualizacao         *mapper.Field[*string]
	ClienteFone               *mapper.Field[*string]
	ClienteTelefoneComercial  *mapper.Field[*string]
	ClienteIdOperadoraCelular *mapper.Field[*string]
	ClienteTelefoneCelular    *mapper.Field[*string]
	ClienteWhatsapp           *mapper.Field[*string]
	ClienteRamal              *mapper.Field[*string]
	ClienteEmail              *mapper.Field[*string]
	ClienteContato            *mapper.Field[*string]
	ClienteWebsite            *mapper.Field[*string]
	ClienteSkype              *mapper.Field[*string]
	ClienteFacebook           *mapper.Field[*string]
	AtualizarCliente          *mapper.Field[*string]
	LatitudeCli               *mapper.Field[*string]
	LongitudeCli              *mapper.Field[*string]
	AtualizarLogin            *mapper.Field[*string]
	LatitudeLogin             *mapper.Field[*string]
	LongitudeLogin            *mapper.Field[*string]
}

func NewAtendimentoContext(manager interfaces.ISelectManager) (*AtendimentoContext, error) {
	model := &AtendimentoModel{}
	context := basetable.NewContext(atendimentoTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append su_ticket fields: %w", err)
	}

	result := &AtendimentoContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize su_ticket fields: %w", err)
	}
	return result, nil
}
