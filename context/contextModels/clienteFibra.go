package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const clienteFibraTable = "radpop_radio_cliente_fibra"

type ClienteFibraModel struct {
	Id                    *int    `json:"id"`
	IdTransmissor         int     `json:"id_transmissor"`
	Nome                  string  `json:"nome"`
	RadpopEstrutura       string  `json:"radpop_estrutura"`
	IdProjeto             *int    `json:"id_projeto"`
	IdCaixaFtth           *int    `json:"id_caixa_ftth"`
	PortaFtth             *string `json:"porta_ftth"`
	IdHardware            *int    `json:"id_hardware"`
	IdContrato            *int    `json:"id_contrato"`
	IdLogin               *int    `json:"id_login"`
	IdRamal               *int    `json:"id_ramal"`
	Mac                   *string `json:"mac"`
	IdPerfil              *int    `json:"id_perfil"`
	Ponid                 *string `json:"ponid"`
	Vlan                  *string `json:"vlan"`
	OnuNumero             *string `json:"onu_numero"`
	Gemport               *string `json:"gemport"`
	ServicePort           *string `json:"service_port"`
	Comandos              *string `json:"comandos"`
	IdChamadoRadpop       *string `json:"id_chamado_radpop"`
	TipoOperacao          *string `json:"tipo_operacao"`
	VlanPppoe             *string `json:"vlan_pppoe"`
	VlanDhcp              *string `json:"vlan_dhcp"`
	VlanTr69              *string `json:"vlan_tr69"`
	VlanIptv              *string `json:"vlan_iptv"`
	VlanVoip              *string `json:"vlan_voip"`
	VlanOutros            *string `json:"vlan_outros"`
	IpGerencia            *string `json:"ip_gerencia"`
	LoginOnuCliente       *string `json:"login_onu_cliente"`
	SenhaOnuCliente       *string `json:"senha_onu_cliente"`
	PortaTelnetOnuCliente *string `json:"porta_telnet_onu_cliente"`
	PortaWebOnuCliente    *string `json:"porta_web_onu_cliente"`
	PerfilOnuCliente      *int    `json:"perfil_onu_cliente"`
	ScriptOnuCliente      *string `json:"script_onu_cliente"`
	OnuTipo               *string `json:"onu_tipo"`
	Slotno                *string `json:"slotno"`
	Ponno                 *string `json:"ponno"`
	OnuRedeNeutra         *string `json:"onu_rede_neutra"`
	IdRadpopRadioPorta    *int    `json:"id_radpop_radio_porta"`
	TipoAutenticacao      *string `json:"tipo_autenticacao"`
	Versao                *string `json:"versao"`
	SinalRx               *string `json:"sinal_rx"`
	SinalTx               *string `json:"sinal_tx"`
	Temperatura           *string `json:"temperatura"`
	Voltagem              *string `json:"voltagem"`
	DataSinal             *string `json:"data_sinal"`
	CausaUltimaQueda      *string `json:"causa_ultima_queda"`
	Senorid               *string `json:"senorid"`
	DistanciaOnu          *string `json:"distancia_onu"`
	IdOnuUnms             *string `json:"id_onu_unms"`
	IdActivity            *string `json:"id_activity"`
	EnderecoPadraoCliente *string `json:"endereco_padrao_cliente"`
	CondominioCliente     *int    `json:"condominio_cliente"`
	IdCondominio          *int    `json:"id_condominio"`
	BlocoCliente          *string `json:"bloco_cliente"`
	Bloco                 *string `json:"bloco"`
	ApartamentoCliente    *string `json:"apartamento_cliente"`
	Apartamento           *string `json:"apartamento"`
	CepCliente            *string `json:"cep_cliente"`
	Cep                   *string `json:"cep"`
	EnderecoCliente       *string `json:"endereco_cliente"`
	Endereco              *string `json:"endereco"`
	NumeroCliente         *string `json:"numero_cliente"`
	Numero                *string `json:"numero"`
	BairroCliente         *string `json:"bairro_cliente"`
	Bairro                *string `json:"bairro"`
	CidadeCliente         *int    `json:"cidade_cliente"`
	Cidade                *int    `json:"cidade"`
	ReferenciaCliente     *string `json:"referencia_cliente"`
	Referencia            *string `json:"referencia"`
	ComplementoCliente    *string `json:"complemento_cliente"`
	Complemento           *string `json:"complemento"`
	Latitude              *string `json:"latitude"`
	Longitude             *string `json:"longitude"`
}

type ClienteFibraContext struct {
	*basetable.Context[ClienteFibraModel]
	Id                    *mapper.Field[*int]
	IdTransmissor         *mapper.Field[int]
	Nome                  *mapper.Field[string]
	RadpopEstrutura       *mapper.Field[string]
	IdProjeto             *mapper.Field[*int]
	IdCaixaFtth           *mapper.Field[*int]
	PortaFtth             *mapper.Field[*string]
	IdHardware            *mapper.Field[*int]
	IdContrato            *mapper.Field[*int]
	IdLogin               *mapper.Field[*int]
	IdRamal               *mapper.Field[*int]
	Mac                   *mapper.Field[*string]
	IdPerfil              *mapper.Field[*int]
	Ponid                 *mapper.Field[*string]
	Vlan                  *mapper.Field[*string]
	OnuNumero             *mapper.Field[*string]
	Gemport               *mapper.Field[*string]
	ServicePort           *mapper.Field[*string]
	Comandos              *mapper.Field[*string]
	IdChamadoRadpop       *mapper.Field[*string]
	TipoOperacao          *mapper.Field[*string]
	VlanPppoe             *mapper.Field[*string]
	VlanDhcp              *mapper.Field[*string]
	VlanTr69              *mapper.Field[*string]
	VlanIptv              *mapper.Field[*string]
	VlanVoip              *mapper.Field[*string]
	VlanOutros            *mapper.Field[*string]
	IpGerencia            *mapper.Field[*string]
	LoginOnuCliente       *mapper.Field[*string]
	SenhaOnuCliente       *mapper.Field[*string]
	PortaTelnetOnuCliente *mapper.Field[*string]
	PortaWebOnuCliente    *mapper.Field[*string]
	PerfilOnuCliente      *mapper.Field[*int]
	ScriptOnuCliente      *mapper.Field[*string]
	OnuTipo               *mapper.Field[*string]
	Slotno                *mapper.Field[*string]
	Ponno                 *mapper.Field[*string]
	OnuRedeNeutra         *mapper.Field[*string]
	IdRadpopRadioPorta    *mapper.Field[*int]
	TipoAutenticacao      *mapper.Field[*string]
	Versao                *mapper.Field[*string]
	SinalRx               *mapper.Field[*string]
	SinalTx               *mapper.Field[*string]
	Temperatura           *mapper.Field[*string]
	Voltagem              *mapper.Field[*string]
	DataSinal             *mapper.Field[*string]
	CausaUltimaQueda      *mapper.Field[*string]
	Senorid               *mapper.Field[*string]
	DistanciaOnu          *mapper.Field[*string]
	IdOnuUnms             *mapper.Field[*string]
	IdActivity            *mapper.Field[*string]
	EnderecoPadraoCliente *mapper.Field[*string]
	CondominioCliente     *mapper.Field[*int]
	IdCondominio          *mapper.Field[*int]
	BlocoCliente          *mapper.Field[*string]
	Bloco                 *mapper.Field[*string]
	ApartamentoCliente    *mapper.Field[*string]
	Apartamento           *mapper.Field[*string]
	CepCliente            *mapper.Field[*string]
	Cep                   *mapper.Field[*string]
	EnderecoCliente       *mapper.Field[*string]
	Endereco              *mapper.Field[*string]
	NumeroCliente         *mapper.Field[*string]
	Numero                *mapper.Field[*string]
	BairroCliente         *mapper.Field[*string]
	Bairro                *mapper.Field[*string]
	CidadeCliente         *mapper.Field[*int]
	Cidade                *mapper.Field[*int]
	ReferenciaCliente     *mapper.Field[*string]
	Referencia            *mapper.Field[*string]
	ComplementoCliente    *mapper.Field[*string]
	Complemento           *mapper.Field[*string]
	Latitude              *mapper.Field[*string]
	Longitude             *mapper.Field[*string]
}

func NewClienteFibraContext(manager interfaces.ISelectManager) (*ClienteFibraContext, error) {
	model := &ClienteFibraModel{}
	context := basetable.NewContext(clienteFibraTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append cliente fibra fields: %w", err)
	}

	result := &ClienteFibraContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize cliente fibra fields: %w", err)
	}

	return result, nil
}
