package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const vendedorTable = "vendedor"

type VendedorModel struct {
	Id                      *int    `json:"id"`
	Nome                    string  `json:"nome"`
	Comissao                string  `json:"comissao"`
	IdCidade                int     `json:"id_cidade"`
	ComissaoPercRecebimento *string `json:"comissao_perc_recebimento"`
	ComissaoV               *string `json:"comissao_v"`
	Endereco                *string `json:"endereco"`
	Bairro                  *string `json:"bairro"`
	Telefone                *string `json:"telefone"`
	Celular                 *string `json:"celular"`
	CnpjCpf                 *string `json:"cnpj_cpf"`
	IeRg                    *string `json:"ie_rg"`
	Email                   *string `json:"email"`
	PipeIdUsuario           *string `json:"pipe_id_usuario"`
	Status                  string  `json:"status"`
	UltimaAtualizacao       *string `json:"ultima_atualizacao"`
	CorNoMapa               *string `json:"cor_no_mapa"`
}

type VendedorContext struct {
	*basetable.Context[VendedorModel]
	Id                      *mapper.Field[*int]
	Nome                    *mapper.Field[string]
	Comissao                *mapper.Field[string]
	IdCidade                *mapper.Field[int]
	ComissaoPercRecebimento *mapper.Field[*string]
	ComissaoV               *mapper.Field[*string]
	Endereco                *mapper.Field[*string]
	Bairro                  *mapper.Field[*string]
	Telefone                *mapper.Field[*string]
	Celular                 *mapper.Field[*string]
	CnpjCpf                 *mapper.Field[*string]
	IeRg                    *mapper.Field[*string]
	Email                   *mapper.Field[*string]
	PipeIdUsuario           *mapper.Field[*string]
	Status                  *mapper.Field[string]
	UltimaAtualizacao       *mapper.Field[*string]
	CorNoMapa               *mapper.Field[*string]
}

func NewVendedorContext(manager interfaces.ISelectManager) (*VendedorContext, error) {
	model := &VendedorModel{}
	context := basetable.NewContext(vendedorTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append vendedor fields: %w", err)
	}

	result := &VendedorContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize vendedor fields: %w", err)
	}
	return result, nil
}
