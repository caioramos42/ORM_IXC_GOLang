package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const usuarioTVTable = "tv_usuarios"

type UsuarioTVModel struct {
	IdContrato            *int    `json:"id_contrato"`
	Id                    *int    `json:"id"`
	Plataforma            *string `json:"plataforma"`
	IdIntegracao          *int    `json:"id_integracao"`
	Api                   *string `json:"api"`
	ConnectionTypeTv      *string `json:"connection_type_tv"`
	IdVdContratosProdutos *int    `json:"id_vd_contratos_produtos"`
	AccountId             *string `json:"account_id"`
	IdLoginPlataforma     *string `json:"id_login_plataforma"`
	UsarEmailPrincipal    *string `json:"usar_email_principal"`
	ProfileName           *string `json:"profile_name"`
	Pin                   *string `json:"pin"`
	Birthday              *string `json:"birthday"`
	Login                 *string `json:"login"`
	Senha                 *string `json:"senha"`
	TokenAssinanteWatch   *string `json:"token_assinante_watch"`
	StatusAssinanteWatch  *string `json:"status_assinante_watch"`
	IdPortal              *string `json:"id_portal"`
	ControleDosPais       *string `json:"controle_dos_pais"`
	MacDevices            *string `json:"mac_devices"`
	IdDealer              *string `json:"id_dealer"`
	Version               *string `json:"version"`
	Ip                    *string `json:"ip"`
	AccountNumber         *string `json:"account_number"`
	IdEquipamentos        *string `json:"id_equipamentos"`
	Online                *string `json:"online"`
	DeviceLimitId         *int    `json:"device_limit_id"`
	DicaPlayhub           *string `json:"dica_playhub"`
	NumberDevices         *string `json:"number_devices"`
	CriadoEm              *string `json:"criado_em"`
}

type UsuarioTVContext struct {
	*basetable.Context[UsuarioTVModel]
	IdContrato            *mapper.Field[*int]
	Id                    *mapper.Field[*int]
	Plataforma            *mapper.Field[*string]
	IdIntegracao          *mapper.Field[*int]
	Api                   *mapper.Field[*string]
	ConnectionTypeTv      *mapper.Field[*string]
	IdVdContratosProdutos *mapper.Field[*int]
	AccountId             *mapper.Field[*string]
	IdLoginPlataforma     *mapper.Field[*string]
	UsarEmailPrincipal    *mapper.Field[*string]
	ProfileName           *mapper.Field[*string]
	Pin                   *mapper.Field[*string]
	Birthday              *mapper.Field[*string]
	Login                 *mapper.Field[*string]
	Senha                 *mapper.Field[*string]
	TokenAssinanteWatch   *mapper.Field[*string]
	StatusAssinanteWatch  *mapper.Field[*string]
	IdPortal              *mapper.Field[*string]
	ControleDosPais       *mapper.Field[*string]
	MacDevices            *mapper.Field[*string]
	IdDealer              *mapper.Field[*string]
	Version               *mapper.Field[*string]
	Ip                    *mapper.Field[*string]
	AccountNumber         *mapper.Field[*string]
	IdEquipamentos        *mapper.Field[*string]
	Online                *mapper.Field[*string]
	DeviceLimitId         *mapper.Field[*int]
	DicaPlayhub           *mapper.Field[*string]
	NumberDevices         *mapper.Field[*string]
	CriadoEm              *mapper.Field[*string]
}

func NewUsuarioTVContext(manager interfaces.ISelectManager) (*UsuarioTVContext, error) {
	model := &UsuarioTVModel{}
	context := basetable.NewContext(usuarioTVTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append tv_usuarios fields: %w", err)
	}

	result := &UsuarioTVContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize tv_usuarios fields: %w", err)
	}
	return result, nil
}
