package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const usuariosSVATable = "sva_usuarios"

type UsuariosSVAModel struct {
	IdContrato             int     `json:"id_contrato"`
	IdIntegracao           int     `json:"id_integracao"`
	Id                     *int    `json:"id"`
	IdProdutoContrato      *int    `json:"id_produto_contrato"`
	Autenticacao           *string `json:"autenticacao"`
	DicaAutenticacao       *string `json:"dica_autenticacao"`
	UsarEmail              *string `json:"usar_email"`
	CnpjCpf                *string `json:"cnpj_cpf"`
	TipoComunicacao        *string `json:"tipo_comunicacao"`
	User                   *string `json:"user"`
	Senha                  *string `json:"senha"`
	DicaLogin              *string `json:"dica_login"`
	Msisdn                 *string `json:"msisdn"`
	UsuariosAdicionais     *string `json:"usuarios_adicionais"`
	TipoDispositivo        *string `json:"tipo_dispositivo"`
	QuantidadeDispositivos *string `json:"quantidade_dispositivos"`
	RedirectUrl            *string `json:"redirect_url"`
	SubDominio             *string `json:"sub_dominio"`
	UserId                 *string `json:"user_id"`
	SubscriptionId         *string `json:"subscription_id"`
	CriadoEm               *string `json:"criado_em"`
	StatusIntegracao       *string `json:"status_integracao"`
}

type UsuariosSVAContext struct {
	*basetable.Context[UsuariosSVAModel]
	IdContrato             *mapper.Field[int]
	IdIntegracao           *mapper.Field[int]
	Id                     *mapper.Field[*int]
	IdProdutoContrato      *mapper.Field[*int]
	Autenticacao           *mapper.Field[*string]
	DicaAutenticacao       *mapper.Field[*string]
	UsarEmail              *mapper.Field[*string]
	CnpjCpf                *mapper.Field[*string]
	TipoComunicacao        *mapper.Field[*string]
	User                   *mapper.Field[*string]
	Senha                  *mapper.Field[*string]
	DicaLogin              *mapper.Field[*string]
	Msisdn                 *mapper.Field[*string]
	UsuariosAdicionais     *mapper.Field[*string]
	TipoDispositivo        *mapper.Field[*string]
	QuantidadeDispositivos *mapper.Field[*string]
	RedirectUrl            *mapper.Field[*string]
	SubDominio             *mapper.Field[*string]
	UserId                 *mapper.Field[*string]
	SubscriptionId         *mapper.Field[*string]
	CriadoEm               *mapper.Field[*string]
	StatusIntegracao       *mapper.Field[*string]
}

func NewUsuariosSVAContext(manager interfaces.ISelectManager) (*UsuariosSVAContext, error) {
	model := &UsuariosSVAModel{}
	context := basetable.NewContext(usuariosSVATable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append sva_usuarios fields: %w", err)
	}

	result := &UsuariosSVAContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize sva_usuarios fields: %w", err)
	}
	return result, nil
}
