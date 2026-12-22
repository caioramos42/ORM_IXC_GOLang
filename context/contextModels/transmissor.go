package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const transmissorTable = "radpop_radio"

type TransmissorModel struct {
	Id                  *int    `json:"id"`
	Descricao           string  `json:"descricao"`
	IdPop               int     `json:"id_pop"`
	Ip                  string  `json:"ip"`
	Login               string  `json:"login"`
	Senha               string  `json:"senha"`
	LoginHw             *string `json:"login_hw"`
	SenhaHw             *string `json:"senha_hw"`
	FabricanteModelo    string  `json:"fabricante_modelo"`
	PerfilFibraPadrao   *int    `json:"perfil_fibra_padrao"`
	PortaSsh            *string `json:"porta_ssh"`
	PortaTelnet         *string `json:"porta_telnet"`
	HttpdPort           *string `json:"httpd_port"`
	IdProvSnmp          *int    `json:"id_prov_snmp"`
	PortaApi            *string `json:"porta_api"`
	Timeout             *string `json:"timeout"`
	Ativo               string  `json:"ativo"`
	CorMapa             *string `json:"cor_mapa"`
	IdPadraoCores       *int    `json:"id_padrao_cores"`
	IpAnm               *string `json:"ip_anm"`
	LoginAnm            *string `json:"login_anm"`
	SenhaAnm            *string `json:"senha_anm"`
	PortaTelnetTl1      *string `json:"porta_telnet_tl1"`
	Gabinete            *string `json:"gabinete"`
	Subrack             *string `json:"subrack"`
	UsaSmart            *string `json:"usa_smart"`
	IdServidorUnms      *int    `json:"id_servidor_unms"`
	IdOltUnms           *string `json:"id_olt_unms"`
	IdOltConscius       *string `json:"id_olt_conscius"`
	IdOltExterno        *string `json:"id_olt_externo"`
	ConexoesUlltimaData *string `json:"conexoes_ulltima_data"`
	ConexoesUltima      *string `json:"conexoes_ultima"`
	Fwversion           *string `json:"fwversion"`
	Uptime              *string `json:"uptime"`
	Time                *string `json:"time"`
	Modelo              *string `json:"modelo"`
	CpuLoad             *string `json:"cpu_load"`
	TotalMemory         *string `json:"total_memory"`
	FreeMemory          *string `json:"free_memory"`
	Temperatura         *string `json:"temperatura"`
	Voltagem            *string `json:"voltagem"`
	CurrentFirmware     *string `json:"current_firmware"`
	UpgradeFirmware     *string `json:"upgrade_firmware"`
	IdOlt               *string `json:"id_olt"`
	Autosave            *string `json:"autosave"`
	SpeedLan            *string `json:"speed_lan"`
	SpeedWlan           *string `json:"speed_wlan"`
	Rxrate              *string `json:"rxrate"`
	Txrate              *string `json:"txrate"`
	UsaVpn              string  `json:"usa_vpn"`
	BuscaPotencia       string  `json:"busca_potencia"`
	PerfilNeutroBridge  *int    `json:"perfil_neutro_bridge"`
	PerfilNeutroRouter  *int    `json:"perfil_neutro_router"`
	IdPvGrupoBackup     *int    `json:"id_pv_grupo_backup"`
	OperadorNeutro      *int    `json:"operador_neutro"`
}

type TransmissorContext struct {
	*basetable.Context[TransmissorModel]
	Id                  *mapper.Field[*int]
	Descricao           *mapper.Field[string]
	IdPop               *mapper.Field[int]
	Ip                  *mapper.Field[string]
	Login               *mapper.Field[string]
	Senha               *mapper.Field[string]
	LoginHw             *mapper.Field[*string]
	SenhaHw             *mapper.Field[*string]
	FabricanteModelo    *mapper.Field[string]
	PerfilFibraPadrao   *mapper.Field[*int]
	PortaSsh            *mapper.Field[*string]
	PortaTelnet         *mapper.Field[*string]
	HttpdPort           *mapper.Field[*string]
	IdProvSnmp          *mapper.Field[*int]
	PortaApi            *mapper.Field[*string]
	Timeout             *mapper.Field[*string]
	Ativo               *mapper.Field[string]
	CorMapa             *mapper.Field[*string]
	IdPadraoCores       *mapper.Field[*int]
	IpAnm               *mapper.Field[*string]
	LoginAnm            *mapper.Field[*string]
	SenhaAnm            *mapper.Field[*string]
	PortaTelnetTl1      *mapper.Field[*string]
	Gabinete            *mapper.Field[*string]
	Subrack             *mapper.Field[*string]
	UsaSmart            *mapper.Field[*string]
	IdServidorUnms      *mapper.Field[*int]
	IdOltUnms           *mapper.Field[*string]
	IdOltConscius       *mapper.Field[*string]
	IdOltExterno        *mapper.Field[*string]
	ConexoesUlltimaData *mapper.Field[*string]
	ConexoesUltima      *mapper.Field[*string]
	Fwversion           *mapper.Field[*string]
	Uptime              *mapper.Field[*string]
	Time                *mapper.Field[*string]
	Modelo              *mapper.Field[*string]
	CpuLoad             *mapper.Field[*string]
	TotalMemory         *mapper.Field[*string]
	FreeMemory          *mapper.Field[*string]
	Temperatura         *mapper.Field[*string]
	Voltagem            *mapper.Field[*string]
	CurrentFirmware     *mapper.Field[*string]
	UpgradeFirmware     *mapper.Field[*string]
	IdOlt               *mapper.Field[*string]
	Autosave            *mapper.Field[*string]
	SpeedLan            *mapper.Field[*string]
	SpeedWlan           *mapper.Field[*string]
	Rxrate              *mapper.Field[*string]
	Txrate              *mapper.Field[*string]
	UsaVpn              *mapper.Field[string]
	BuscaPotencia       *mapper.Field[string]
	PerfilNeutroBridge  *mapper.Field[*int]
	PerfilNeutroRouter  *mapper.Field[*int]
	IdPvGrupoBackup     *mapper.Field[*int]
	OperadorNeutro      *mapper.Field[*int]
}

func NewTransmissorContext(manager interfaces.ISelectManager) (*TransmissorContext, error) {
	model := &TransmissorModel{}
	context := basetable.NewContext(transmissorTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append radpop_radio fields: %w", err)
	}

	result := &TransmissorContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize radpop_radio fields: %w", err)
	}
	return result, nil
}
