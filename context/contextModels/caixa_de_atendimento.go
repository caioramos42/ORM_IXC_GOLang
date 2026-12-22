package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const caixaDeAtendimentoTable = "rad_caixa_ftth"

type CaixaDeAtendimentoModel struct {
	Id                *int    `json:"id"`
	Descricao         string  `json:"descricao"`
	IdProjeto         int     `json:"id_projeto"`
	Tipo              *string `json:"tipo"`
	IdTransmissor     *int    `json:"id_transmissor"`
	IdInterface       *int    `json:"id_interface"`
	IdTecnologia      *int    `json:"id_tecnologia"`
	Capacidade        *string `json:"capacidade"`
	CodigoEstiloCaixa string  `json:"codigo_estilo_caixa"`
	ObsCaixaFtth      *string `json:"obs_caixa_ftth"`
	Status            *string `json:"status"`
	Idx               *string `json:"idx"`
	UltimaAtualizacao *string `json:"ultima_atualizacao"`
	Cep               *string `json:"cep"`
	Endereco          *string `json:"endereco"`
	Numero            *string `json:"numero"`
	Bairro            *string `json:"bairro"`
	IdCidade          *int    `json:"id_cidade"`
	Latitude          *string `json:"latitude"`
	Longitude         *string `json:"longitude"`
}

type CaixaDeAtendimentoContext struct {
	*basetable.Context[CaixaDeAtendimentoModel]
	Id                *mapper.Field[*int]
	Descricao         *mapper.Field[string]
	IdProjeto         *mapper.Field[int]
	Tipo              *mapper.Field[*string]
	IdTransmissor     *mapper.Field[*int]
	IdInterface       *mapper.Field[*int]
	IdTecnologia      *mapper.Field[*int]
	Capacidade        *mapper.Field[*string]
	CodigoEstiloCaixa *mapper.Field[string]
	ObsCaixaFtth      *mapper.Field[*string]
	Status            *mapper.Field[*string]
	Idx               *mapper.Field[*string]
	UltimaAtualizacao *mapper.Field[*string]
	Cep               *mapper.Field[*string]
	Endereco          *mapper.Field[*string]
	Numero            *mapper.Field[*string]
	Bairro            *mapper.Field[*string]
	IdCidade          *mapper.Field[*int]
	Latitude          *mapper.Field[*string]
	Longitude         *mapper.Field[*string]
}

func NewCaixaDeAtendimentoContext(manager interfaces.ISelectManager) (*CaixaDeAtendimentoContext, error) {
	model := &CaixaDeAtendimentoModel{}
	context := basetable.NewContext(caixaDeAtendimentoTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append rad_caixa_ftth fields: %w", err)
	}

	result := &CaixaDeAtendimentoContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize rad_caixa_ftth fields: %w", err)
	}
	return result, nil
}
