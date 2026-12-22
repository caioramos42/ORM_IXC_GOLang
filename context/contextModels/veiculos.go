package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const veiculosTable = "veiculos"

type VeiculosModel struct {
	UfVeiculo                                  int     `json:"uf_veiculo"`
	Descricao                                  string  `json:"descricao"`
	Renavam                                    string  `json:"renavam"`
	Placa                                      string  `json:"placa"`
	Id                                         *int    `json:"id"`
	Status                                     *string `json:"status"`
	IdFilial                                   *int    `json:"id_filial"`
	CondutorPrincipal                          *int    `json:"condutor_principal"`
	PlacaTipo                                  *string `json:"placa_tipo"`
	PlacaAnterior                              *string `json:"placa_anterior"`
	AnoFabricacao                              *string `json:"ano_fabricacao"`
	AnoModelo                                  *string `json:"ano_modelo"`
	NumeroCrv                                  *string `json:"numero_crv"`
	Cor                                        *string `json:"cor"`
	Chassi                                     *string `json:"chassi"`
	CategoriaVeiculo                           *string `json:"categoria_veiculo"`
	CaminhaoQtdeEixos                          *string `json:"caminhao_qtde_eixos"`
	CombustivelTipo                            *string `json:"combustivel_tipo"`
	TipoRodado                                 *string `json:"tipo_rodado"`
	TipoCarroceria                             *string `json:"tipo_carroceria"`
	Tara                                       *string `json:"tara"`
	CapacidadeKg                               *string `json:"capacidade_kg"`
	CapacidadeM3                               *string `json:"capacidade_m3"`
	DataAquisicao                              *string `json:"data_aquisicao"`
	DataVenda                                  *string `json:"data_venda"`
	CentroCustoRegraRateio                     *string `json:"centro_custo_regra_rateio"`
	IdCentroCustoCategoriaFiltro               *int    `json:"id_centro_custo_categoria_filtro"`
	IdCentroCustoCriterioRateio                *int    `json:"id_centro_custo_criterio_rateio"`
	IdCentroCustoRelCentroCustoCategoriaPadrao *int    `json:"id_centro_custo_rel_centro_custo_categoria_padrao"`
	Oleo                                       *string `json:"oleo"`
	DataUltimaTrocaOleo                        *string `json:"data_ultima_troca_oleo"`
	DataProximaTrocaOleo                       *string `json:"data_proxima_troca_oleo"`
	AvisoTrocaOleoDiasAntes                    *string `json:"aviso_troca_oleo_dias_antes"`
	IntervaloDiasEntreRevisoes                 *string `json:"intervalo_dias_entre_revisoes"`
	DataRevisao                                *string `json:"data_revisao"`
	DataProximaRevisao                         *string `json:"data_proxima_revisao"`
	AvisoRevisaoDiasAntes                      *string `json:"aviso_revisao_dias_antes"`
	Observacao                                 *string `json:"observacao"`
	FieldsetDistancia                          *string `json:"fieldset_distancia"`
	Hodometro                                  *string `json:"hodometro"`
	Reastreador                                *string `json:"reastreador"`
	StatusVeiculos                             *string `json:"status_veiculos"`
}

type VeiculosContext struct {
	*basetable.Context[VeiculosModel]
	UfVeiculo                                  *mapper.Field[int]
	Descricao                                  *mapper.Field[string]
	Renavam                                    *mapper.Field[string]
	Placa                                      *mapper.Field[string]
	Id                                         *mapper.Field[*int]
	Status                                     *mapper.Field[*string]
	IdFilial                                   *mapper.Field[*int]
	CondutorPrincipal                          *mapper.Field[*int]
	PlacaTipo                                  *mapper.Field[*string]
	PlacaAnterior                              *mapper.Field[*string]
	AnoFabricacao                              *mapper.Field[*string]
	AnoModelo                                  *mapper.Field[*string]
	NumeroCrv                                  *mapper.Field[*string]
	Cor                                        *mapper.Field[*string]
	Chassi                                     *mapper.Field[*string]
	CategoriaVeiculo                           *mapper.Field[*string]
	CaminhaoQtdeEixos                          *mapper.Field[*string]
	CombustivelTipo                            *mapper.Field[*string]
	TipoRodado                                 *mapper.Field[*string]
	TipoCarroceria                             *mapper.Field[*string]
	Tara                                       *mapper.Field[*string]
	CapacidadeKg                               *mapper.Field[*string]
	CapacidadeM3                               *mapper.Field[*string]
	DataAquisicao                              *mapper.Field[*string]
	DataVenda                                  *mapper.Field[*string]
	CentroCustoRegraRateio                     *mapper.Field[*string]
	IdCentroCustoCategoriaFiltro               *mapper.Field[*int]
	IdCentroCustoCriterioRateio                *mapper.Field[*int]
	IdCentroCustoRelCentroCustoCategoriaPadrao *mapper.Field[*int]
	Oleo                                       *mapper.Field[*string]
	DataUltimaTrocaOleo                        *mapper.Field[*string]
	DataProximaTrocaOleo                       *mapper.Field[*string]
	AvisoTrocaOleoDiasAntes                    *mapper.Field[*string]
	IntervaloDiasEntreRevisoes                 *mapper.Field[*string]
	DataRevisao                                *mapper.Field[*string]
	DataProximaRevisao                         *mapper.Field[*string]
	AvisoRevisaoDiasAntes                      *mapper.Field[*string]
	Observacao                                 *mapper.Field[*string]
	FieldsetDistancia                          *mapper.Field[*string]
	Hodometro                                  *mapper.Field[*string]
	Reastreador                                *mapper.Field[*string]
	StatusVeiculos                             *mapper.Field[*string]
}

func NewVeiculosContext(manager interfaces.ISelectManager) (*VeiculosContext, error) {
	model := &VeiculosModel{}
	context := basetable.NewContext(veiculosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append veiculos fields: %w", err)
	}

	result := &VeiculosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize veiculos fields: %w", err)
	}
	return result, nil
}
