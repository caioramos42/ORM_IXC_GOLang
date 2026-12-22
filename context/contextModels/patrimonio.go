package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const patrimonioTable = "patrimonio"

type PatrimonioModel struct {
	Serial                       string  `json:"serial"`
	IdFilial                     int     `json:"id_filial"`
	IdProduto                    int     `json:"id_produto"`
	Descricao                    string  `json:"descricao"`
	DataAquisicao                string  `json:"data_aquisicao"`
	Id                           *int    `json:"id"`
	IdFornecedor                 *int    `json:"id_fornecedor"`
	IdMac                        *string `json:"id_mac"`
	SerialFornecedor             *string `json:"serial_fornecedor"`
	GarantiaAte                  *string `json:"garantia_ate"`
	IdAlmoxarifado               *int    `json:"id_almoxarifado"`
	NumeroNf                     *string `json:"numero_nf"`
	ValorBem                     *string `json:"valor_bem"`
	DepartamentoId               *int    `json:"departamento_id"`
	ResponsavelId                *int    `json:"responsavel_id"`
	ValorResidual                *string `json:"valor_residual"`
	IdContratoComodato           *int    `json:"id_contrato_comodato"`
	IdClienteComodato            *int    `json:"id_cliente_comodato"`
	Situacao                     string  `json:"situacao"`
	Estado                       string  `json:"estado"`
	IdMovimentoProduto           *string `json:"id_movimento_produto"`
	EmLaboratorio                *string `json:"em_laboratorio"`
	AguardandoInstalacao         *string `json:"aguardando_instalacao"`
	ValidacaoFormPatrimonio      *string `json:"validacao_form_patrimonio"`
	DicaAbaIndisponivel          *string `json:"dica_aba_indisponivel"`
	FinalidadeIndisponivel       *string `json:"finalidade_indisponivel"`
	IdFinalidade                 *string `json:"id_finalidade"`
	DataMovimentacaoIndisponivel *string `json:"data_movimentacao_indisponivel"`
	CodPatrimonio                *string `json:"cod_patrimonio"`
	NroPatrimonio                *string `json:"nro_patrimonio"`
	DescricaoIndisponivel        *string `json:"descricao_indisponivel"`
	IdPedidoOs                   *string `json:"id_pedido_os"`
}

type PatrimonioContext struct {
	*basetable.Context[PatrimonioModel]
	Serial                       *mapper.Field[string]
	IdFilial                     *mapper.Field[int]
	IdProduto                    *mapper.Field[int]
	Descricao                    *mapper.Field[string]
	DataAquisicao                *mapper.Field[string]
	Id                           *mapper.Field[*int]
	IdFornecedor                 *mapper.Field[*int]
	IdMac                        *mapper.Field[*string]
	SerialFornecedor             *mapper.Field[*string]
	GarantiaAte                  *mapper.Field[*string]
	IdAlmoxarifado               *mapper.Field[*int]
	NumeroNf                     *mapper.Field[*string]
	ValorBem                     *mapper.Field[*string]
	DepartamentoId               *mapper.Field[*int]
	ResponsavelId                *mapper.Field[*int]
	ValorResidual                *mapper.Field[*string]
	IdContratoComodato           *mapper.Field[*int]
	IdClienteComodato            *mapper.Field[*int]
	Situacao                     *mapper.Field[string]
	Estado                       *mapper.Field[string]
	IdMovimentoProduto           *mapper.Field[*string]
	EmLaboratorio                *mapper.Field[*string]
	AguardandoInstalacao         *mapper.Field[*string]
	ValidacaoFormPatrimonio      *mapper.Field[*string]
	DicaAbaIndisponivel          *mapper.Field[*string]
	FinalidadeIndisponivel       *mapper.Field[*string]
	IdFinalidade                 *mapper.Field[*string]
	DataMovimentacaoIndisponivel *mapper.Field[*string]
	CodPatrimonio                *mapper.Field[*string]
	NroPatrimonio                *mapper.Field[*string]
	DescricaoIndisponivel        *mapper.Field[*string]
	IdPedidoOs                   *mapper.Field[*string]
}

func NewPatrimonioContext(manager interfaces.ISelectManager) (*PatrimonioContext, error) {
	model := &PatrimonioModel{}
	context := basetable.NewContext(patrimonioTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append patrimonio fields: %w", err)
	}

	result := &PatrimonioContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize patrimonio fields: %w", err)
	}
	return result, nil
}
