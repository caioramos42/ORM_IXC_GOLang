package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const radUsuariosTable = "radusuarios"

type RadUsuariosModel struct {
	Id                            *int           `json:"id"`
	TipoConexaoMapa               string         `json:"tipo_conexao_mapa"`
	IdCliente                     int            `json:"id_cliente"`
	IdGrupo                       int            `json:"id_grupo"`
	Login                         string         `json:"login"`
	LoginSimultaneo               string         `json:"login_simultaneo"`
	Autenticacao                  string         `json:"autenticacao"`
	IdIntegracao                  *int           `json:"id_integracao"`
	LteId                         *int           `json:"lte_id"`
	PacoteLte                     *string        `json:"pacote_lte"`
	IdContrato                    *int           `json:"id_contrato"`
	IdFilial                      *int           `json:"id_filial"`
	ContratoPlanoVenda            *string        `json:"contrato_plano_venda_"`
	AgentCircuitId                *string        `json:"agent_circuit_id"`
	SenhaMd5                      string         `json:"senha_md5"`
	Senha                         *string        `json:"senha"`
	PingTraceroute                *string        `json:"ping_traceroute"`
	Ativo                         string         `json:"ativo"`
	Online                        *string        `json:"online"`
	UltimaAtualizacao             *string        `json:"ultima_atualizacao"`
	UsuarioRouter1                *string        `json:"usuario_router1"`
	SenhaRouter1                  *string        `json:"senha_router1"`
	SenhaRouter2                  *string        `json:"senha_router2"`
	SsidRouterWifi                *string        `json:"ssid_router_wifi"`
	SenhaRedeSemFio               *string        `json:"senha_rede_sem_fio"`
	SsidRouterWifi5Ghz            *string        `json:"ssid_router_wifi_5ghz"`
	SenhaRedeSemFio5Ghz           *string        `json:"senha_rede_sem_fio_5ghz"`
	RedirectInterfaces            *string        `json:"redirect_interfaces"`
	Ip                            *string        `json:"ip"`
	IpAviso                       *string        `json:"ip_aviso"`
	AutoPreencherIp               string         `json:"auto_preencher_ip"`
	FixarIp                       string         `json:"fixar_ip"`
	RelacionarIpAoLogin           string         `json:"relacionar_ip_ao_login"`
	FramedPdIpv6                  *string        `json:"framed_pd_ipv6"`
	FramedAutopreencherIpv6       *string        `json:"framed_autopreencher_ipv6"`
	FramedFixarIpv6               *string        `json:"framed_fixar_ipv6"`
	FramedRelacionarIpv6AoLogin   *string        `json:"framed_relacionar_ipv6_ao_login"`
	PdIpv6                        *string        `json:"pd_ipv6"`
	AutoPreencherIpv6             *string        `json:"auto_preencher_ipv6"`
	FixarIpv6                     *string        `json:"fixar_ipv6"`
	RelacionarIpv6AoLogin         *string        `json:"relacionar_ipv6_ao_login"`
	Mac                           *string        `json:"mac"`
	AutenticacaoPorMac            string         `json:"autenticacao_por_mac"`
	UsuarioWpa2Aes                *string        `json:"usuario_wpa2aes"`
	SenhaWpa2Aes                  *string        `json:"senha_wpa2aes"`
	AutenticacaoWpa               *string        `json:"autenticacao_wpa"`
	IdPortaTransmissor            *int           `json:"id_porta_transmissor"`
	AutoPreencherMac              string         `json:"auto_preencher_mac"`
	RelacionarMacAoLogin          string         `json:"relacionar_mac_ao_login"`
	RelacionarConcentradorAoLogin *string        `json:"relacionar_concentrador_ao_login"`
	PoolRadius                    *int           `json:"pool_radius"`
	IdRadgruposPools              *int           `json:"id_radgrupos_pools"`
	IdRadDns                      *int           `json:"id_rad_dns"`
	IdConcentrador                *int           `json:"id_concentrador"`
	IpConcentrador                *string        `json:"ip_concentrador"`
	Interface                     *int           `json:"interface"`
	Vlan                          *string        `json:"vlan"`
	VlanIpRede                    *string        `json:"vlan_ip_rede"`
	GwVlan                        *string        `json:"gw_vlan"`
	ServiceTagVlan                *string        `json:"service_tag_vlan"`
	Mtu                           *string        `json:"mtu"`
	Concentrador                  *string        `json:"concentrador"`
	Conexao                       *string        `json:"conexao"`
	TipoConexao                   *string        `json:"tipo_conexao"`
	PortaHttpNas                  *string        `json:"porta_http_nas"`
	AcctSessionId                 *string        `json:"acct_session_id"`
	TipoVinculoPlano              string         `json:"tipo_vinculo_plano"`
	ClienteTemASenha              *string        `json:"cliente_tem_a_senha"`
	AutenticacaoWps               *string        `json:"autenticacao_wps"`
	AutenticacaoMac               *string        `json:"autenticacao_mac"`
	TipoAcesso                    *string        `json:"tipo_acesso"`
	PortaHttp                     *string        `json:"porta_http"`
	PortaRouter2                  *string        `json:"porta_router2"`
	IpAux                         *string        `json:"ip_aux"`
	PortaAux                      *string        `json:"porta_aux"`
	UltimaConexaoInicial          *string        `json:"ultima_conexao_inicial"`
	UltimaConexaoFinal            *string        `json:"ultima_conexao_final"`
	MotivoDesconexao              *string        `json:"motivo_desconexao"`
	CountDesconexao               *string        `json:"count_desconexao"`
	TempoConexao                  *string        `json:"tempo_conexao"`
	TempoConectado                *string        `json:"tempo_conectado"`
	DownloadAtual                 *string        `json:"download_atual"`
	UploadAtual                   *string        `json:"upload_atual"`
	FranquiaMaximo                *string        `json:"franquia_maximo"`
	FranquiaConsumo               *string        `json:"franquia_consumo"`
	FranquiaConsumoUp             *string        `json:"franquia_consumo_up"`
	FranquiaAtingida              *string        `json:"franquia_atingida"`
	OnuCompartilhada              *string        `json:"onu_compartilhada"`
	IdDfProjeto                   *int           `json:"id_df_projeto"`
	IdTransmissor                 *int           `json:"id_transmissor"`
	ModeloTranmissor              *string        `json:"modelo_tranmissor"`
	InterfaceTransmissao          *int           `json:"interface_transmissao"`
	InterfaceTransmissaoFibra     *int           `json:"interface_transmissao_fibra"`
	IdCaixaFtth                   *int           `json:"id_caixa_ftth"`
	FtthPorta                     *string        `json:"ftth_porta"`
	Tronco                        *string        `json:"tronco"`
	Splitter                      *string        `json:"splitter"`
	OnuMac                        *string        `json:"onu_mac"`
	SinalUltimoAtendimento        *string        `json:"sinal_ultimo_atendimento"`
	IdHardware                    *int           `json:"id_hardware"`
	TipoEquipamento               *string        `json:"tipo_equipamento"`
	MetragemInterna               *string        `json:"metragem_interna"`
	MetragemExterna               *string        `json:"metragem_externa"`
	IdReservaRedeNeutra           *int           `json:"id_reserva_rede_neutra"`
	EnderecoPadraoCliente         string         `json:"endereco_padrao_cliente"`
	Ponta                         *string        `json:"ponta"`
	IdCondominio                  *int           `json:"id_condominio"`
	IdPredio                      *int           `json:"id_predio"`
	CondominioNovo                *int           `json:"condominio_novo"`
	Bloco                         *string        `json:"bloco"`
	BlocoNovo                     *string        `json:"bloco_novo"`
	Apartamento                   *string        `json:"apartamento"`
	ApartamentoNovo               *string        `json:"apartamento_novo"`
	Cep                           *string        `json:"cep"`
	CepNovo                       *string        `json:"cep_novo"`
	Endereco                      *string        `json:"endereco"`
	EnderecoNovo                  *string        `json:"endereco_novo"`
	Numero                        *string        `json:"numero"`
	NumeroNovo                    *string        `json:"numero_novo"`
	Bairro                        *string        `json:"bairro"`
	BairroNovo                    *string        `json:"bairro_novo"`
	Cidade                        *int           `json:"cidade"`
	CidadeNovo                    *int           `json:"cidade_novo"`
	Referencia                    *string        `json:"referencia"`
	ReferenciaNovo                *string        `json:"referencia_novo"`
	Complemento                   *string        `json:"complemento"`
	ComplementoNovo               *string        `json:"complemento_novo"`
	Latitude                      *string        `json:"latitude"`
	LatitudeNovo                  *string        `json:"latitude_novo"`
	Longitude                     *string        `json:"longitude"`
	LongitudeNovo                 *string        `json:"longitude_novo"`
	Obs                           *string        `json:"obs"`
	innerFields                   map[string]any `json:"-"`
}

func (m *RadUsuariosModel) AddInnerFields(table string, fields map[string]any) {
	if m == nil {
		return
	}
	if m.innerFields == nil {
		m.innerFields = make(map[string]any, len(fields))
	}
	for name, value := range fields {
		m.innerFields[table+"."+name] = value
	}
}

func (m RadUsuariosModel) InnerFields() map[string]any {
	fields := make(map[string]any, len(m.innerFields))
	for name, value := range m.innerFields {
		fields[name] = value
	}
	return fields
}

type RadUsuariosContext struct {
	*basetable.Context[RadUsuariosModel]
	Id                            *mapper.Field[*int]
	TipoConexaoMapa               *mapper.Field[string]
	IdCliente                     *mapper.Field[int]
	IdGrupo                       *mapper.Field[int]
	Login                         *mapper.Field[string]
	LoginSimultaneo               *mapper.Field[string]
	Autenticacao                  *mapper.Field[string]
	IdIntegracao                  *mapper.Field[*int]
	LteId                         *mapper.Field[*int]
	PacoteLte                     *mapper.Field[*string]
	IdContrato                    *mapper.Field[*int]
	IdFilial                      *mapper.Field[*int]
	ContratoPlanoVenda            *mapper.Field[*string]
	AgentCircuitId                *mapper.Field[*string]
	SenhaMd5                      *mapper.Field[string]
	Senha                         *mapper.Field[*string]
	PingTraceroute                *mapper.Field[*string]
	Ativo                         *mapper.Field[string]
	Online                        *mapper.Field[*string]
	UltimaAtualizacao             *mapper.Field[*string]
	UsuarioRouter1                *mapper.Field[*string]
	SenhaRouter1                  *mapper.Field[*string]
	SenhaRouter2                  *mapper.Field[*string]
	SsidRouterWifi                *mapper.Field[*string]
	SenhaRedeSemFio               *mapper.Field[*string]
	SsidRouterWifi5Ghz            *mapper.Field[*string]
	SenhaRedeSemFio5Ghz           *mapper.Field[*string]
	RedirectInterfaces            *mapper.Field[*string]
	Ip                            *mapper.Field[*string]
	IpAviso                       *mapper.Field[*string]
	AutoPreencherIp               *mapper.Field[string]
	FixarIp                       *mapper.Field[string]
	RelacionarIpAoLogin           *mapper.Field[string]
	FramedPdIpv6                  *mapper.Field[*string]
	FramedAutopreencherIpv6       *mapper.Field[*string]
	FramedFixarIpv6               *mapper.Field[*string]
	FramedRelacionarIpv6AoLogin   *mapper.Field[*string]
	PdIpv6                        *mapper.Field[*string]
	AutoPreencherIpv6             *mapper.Field[*string]
	FixarIpv6                     *mapper.Field[*string]
	RelacionarIpv6AoLogin         *mapper.Field[*string]
	Mac                           *mapper.Field[*string]
	AutenticacaoPorMac            *mapper.Field[string]
	UsuarioWpa2Aes                *mapper.Field[*string]
	SenhaWpa2Aes                  *mapper.Field[*string]
	AutenticacaoWpa               *mapper.Field[*string]
	IdPortaTransmissor            *mapper.Field[*int]
	AutoPreencherMac              *mapper.Field[string]
	RelacionarMacAoLogin          *mapper.Field[string]
	RelacionarConcentradorAoLogin *mapper.Field[*string]
	PoolRadius                    *mapper.Field[*int]
	IdRadgruposPools              *mapper.Field[*int]
	IdRadDns                      *mapper.Field[*int]
	IdConcentrador                *mapper.Field[*int]
	IpConcentrador                *mapper.Field[*string]
	Interface                     *mapper.Field[*int]
	Vlan                          *mapper.Field[*string]
	VlanIpRede                    *mapper.Field[*string]
	GwVlan                        *mapper.Field[*string]
	ServiceTagVlan                *mapper.Field[*string]
	Mtu                           *mapper.Field[*string]
	Concentrador                  *mapper.Field[*string]
	Conexao                       *mapper.Field[*string]
	TipoConexao                   *mapper.Field[*string]
	PortaHttpNas                  *mapper.Field[*string]
	AcctSessionId                 *mapper.Field[*string]
	TipoVinculoPlano              *mapper.Field[string]
	ClienteTemASenha              *mapper.Field[*string]
	AutenticacaoWps               *mapper.Field[*string]
	AutenticacaoMac               *mapper.Field[*string]
	TipoAcesso                    *mapper.Field[*string]
	PortaHttp                     *mapper.Field[*string]
	PortaRouter2                  *mapper.Field[*string]
	IpAux                         *mapper.Field[*string]
	PortaAux                      *mapper.Field[*string]
	UltimaConexaoInicial          *mapper.Field[*string]
	UltimaConexaoFinal            *mapper.Field[*string]
	MotivoDesconexao              *mapper.Field[*string]
	CountDesconexao               *mapper.Field[*string]
	TempoConexao                  *mapper.Field[*string]
	TempoConectado                *mapper.Field[*string]
	DownloadAtual                 *mapper.Field[*string]
	UploadAtual                   *mapper.Field[*string]
	FranquiaMaximo                *mapper.Field[*string]
	FranquiaConsumo               *mapper.Field[*string]
	FranquiaConsumoUp             *mapper.Field[*string]
	FranquiaAtingida              *mapper.Field[*string]
	OnuCompartilhada              *mapper.Field[*string]
	IdDfProjeto                   *mapper.Field[*int]
	IdTransmissor                 *mapper.Field[*int]
	ModeloTranmissor              *mapper.Field[*string]
	InterfaceTransmissao          *mapper.Field[*int]
	InterfaceTransmissaoFibra     *mapper.Field[*int]
	IdCaixaFtth                   *mapper.Field[*int]
	FtthPorta                     *mapper.Field[*string]
	Tronco                        *mapper.Field[*string]
	Splitter                      *mapper.Field[*string]
	OnuMac                        *mapper.Field[*string]
	SinalUltimoAtendimento        *mapper.Field[*string]
	IdHardware                    *mapper.Field[*int]
	TipoEquipamento               *mapper.Field[*string]
	MetragemInterna               *mapper.Field[*string]
	MetragemExterna               *mapper.Field[*string]
	IdReservaRedeNeutra           *mapper.Field[*int]
	EnderecoPadraoCliente         *mapper.Field[string]
	Ponta                         *mapper.Field[*string]
	IdCondominio                  *mapper.Field[*int]
	IdPredio                      *mapper.Field[*int]
	CondominioNovo                *mapper.Field[*int]
	Bloco                         *mapper.Field[*string]
	BlocoNovo                     *mapper.Field[*string]
	Apartamento                   *mapper.Field[*string]
	ApartamentoNovo               *mapper.Field[*string]
	Cep                           *mapper.Field[*string]
	CepNovo                       *mapper.Field[*string]
	Endereco                      *mapper.Field[*string]
	EnderecoNovo                  *mapper.Field[*string]
	Numero                        *mapper.Field[*string]
	NumeroNovo                    *mapper.Field[*string]
	Bairro                        *mapper.Field[*string]
	BairroNovo                    *mapper.Field[*string]
	Cidade                        *mapper.Field[*int]
	CidadeNovo                    *mapper.Field[*int]
	Referencia                    *mapper.Field[*string]
	ReferenciaNovo                *mapper.Field[*string]
	Complemento                   *mapper.Field[*string]
	ComplementoNovo               *mapper.Field[*string]
	Latitude                      *mapper.Field[*string]
	LatitudeNovo                  *mapper.Field[*string]
	Longitude                     *mapper.Field[*string]
	LongitudeNovo                 *mapper.Field[*string]
	Obs                           *mapper.Field[*string]
}

func NewRadUsuariosContext(manager interfaces.ISelectManager) (*RadUsuariosContext, error) {
	model := &RadUsuariosModel{}
	context := basetable.NewContext(radUsuariosTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append radusuarios fields: %w", err)
	}

	result := &RadUsuariosContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize radusuarios fields: %w", err)
	}

	return result, nil
}
