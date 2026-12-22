package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const tipoDeCobrancaDoContratoTable = "cliente_contrato_tipo"

type TipoDeCobrancaDoContratoModel struct {
	TipoContrato                   string  `json:"tipo_contrato"`
	TipoPagamento                  string  `json:"tipo_pagamento"`
	IdCondicoesPagamento           int     `json:"id_condicoes_pagamento"`
	AvisarDias                     string  `json:"avisar_dias"`
	BloquearDias                   string  `json:"bloquear_dias"`
	QtdPeriodos                    string  `json:"qtd_periodos"`
	Id                             *int    `json:"id"`
	Ativo                          *string `json:"ativo"`
	PagamentoAntecipado            *string `json:"pagamento_antecipado"`
	BasePeriodoPrestacao           string  `json:"base_periodo_prestacao"`
	BloqueioRenegociadoNDias       *string `json:"bloqueio_renegociado_n_dias"`
	FieldsetDica                   *string `json:"fieldset_dica"`
	Periodo                        string  `json:"periodo"`
	Ordem                          *string `json:"ordem"`
	UltimaAtualizacao              *string `json:"ultima_atualizacao"`
	ParcelaCobrarProporcional      *string `json:"parcela_cobrar_proporcional"`
	DiasProporcionalCobMes         *string `json:"dias_proporcional_cob_mes"`
	ParcelasCobAdicional           *string `json:"parcelas_cob_adicional"`
	MaxTitulosAbertosGerarContrato *string `json:"max_titulos_abertos_gerar_contrato"`
	DiasCarenciaPre                *string `json:"dias_carencia_pre"`
}

type TipoDeCobrancaDoContratoContext struct {
	*basetable.Context[TipoDeCobrancaDoContratoModel]
	TipoContrato                   *mapper.Field[string]
	TipoPagamento                  *mapper.Field[string]
	IdCondicoesPagamento           *mapper.Field[int]
	AvisarDias                     *mapper.Field[string]
	BloquearDias                   *mapper.Field[string]
	QtdPeriodos                    *mapper.Field[string]
	Id                             *mapper.Field[*int]
	Ativo                          *mapper.Field[*string]
	PagamentoAntecipado            *mapper.Field[*string]
	BasePeriodoPrestacao           *mapper.Field[string]
	BloqueioRenegociadoNDias       *mapper.Field[*string]
	FieldsetDica                   *mapper.Field[*string]
	Periodo                        *mapper.Field[string]
	Ordem                          *mapper.Field[*string]
	UltimaAtualizacao              *mapper.Field[*string]
	ParcelaCobrarProporcional      *mapper.Field[*string]
	DiasProporcionalCobMes         *mapper.Field[*string]
	ParcelasCobAdicional           *mapper.Field[*string]
	MaxTitulosAbertosGerarContrato *mapper.Field[*string]
	DiasCarenciaPre                *mapper.Field[*string]
}

func NewTipoDeCobrancaDoContratoContext(manager interfaces.ISelectManager) (*TipoDeCobrancaDoContratoContext, error) {
	model := &TipoDeCobrancaDoContratoModel{}
	context := basetable.NewContext(tipoDeCobrancaDoContratoTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append cliente_contrato_tipo fields: %w", err)
	}

	result := &TipoDeCobrancaDoContratoContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize cliente_contrato_tipo fields: %w", err)
	}
	return result, nil
}
