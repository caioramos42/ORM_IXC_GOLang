package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const colaboradoresTable = "funcionarios"

type ColaboradoresModel struct {
	Funcionario                          string  `json:"funcionario"`
	FilialId                             int     `json:"filial_id"`
	Cidade                               int     `json:"cidade"`
	IdConta                              int     `json:"id_conta"`
	EnviaEmailOs                         string  `json:"envia_email_os"`
	EnviaSmsOs                           string  `json:"envia_sms_os"`
	FeriasColaborador                    string  `json:"ferias_colaborador"`
	Id                                   *int    `json:"id"`
	Ativo                                *string `json:"ativo"`
	DataAdmissao                         *string `json:"data_admissao"`
	DataDemissao                         *string `json:"data_demissao"`
	DataNascimento                       *string `json:"data_nascimento"`
	IdFuncao                             *int    `json:"id_funcao"`
	IdDepartamento                       *int    `json:"id_departamento"`
	UsuarioId                            *int    `json:"usuario_id"`
	IdContaOld                           *string `json:"id_conta_old"`
	IdContaDecimoOld                     *string `json:"id_conta_decimo_old"`
	PercenMaxDescAreceber                *string `json:"percen_max_desc_areceber"`
	Obs                                  *string `json:"obs"`
	CtpsSeleciona                        *string `json:"ctps_seleciona"`
	CtpsNumero                           *string `json:"ctps_numero"`
	CtpsSerie                            *string `json:"ctps_serie"`
	CtpsDataEmissao                      *string `json:"ctps_data_emissao"`
	CtpsCidadeEmissao                    *int    `json:"ctps_cidade_emissao"`
	CpfSeleciona                         *string `json:"cpf_seleciona"`
	CpfCnpj                              *string `json:"cpf_cnpj"`
	TipoDocumentoIdentificacaoCol        *string `json:"tipo_documento_identificacao_col"`
	PisSeleciona                         *string `json:"pis_seleciona"`
	PisNumero                            *string `json:"pis_numero"`
	PisData                              *string `json:"pis_data"`
	RgSeleciona                          *string `json:"rg_seleciona"`
	IeIdentidade                         *string `json:"ie_identidade"`
	RgOrgaoEmissor                       *string `json:"rg_orgao_emissor"`
	RgDataEmissao                        *string `json:"rg_data_emissao"`
	Nacionalidade                        *string `json:"nacionalidade"`
	CnhSeleciona                         *string `json:"cnh_seleciona"`
	CnhNumero                            *string `json:"cnh_numero"`
	CnhCategoria                         *string `json:"cnh_categoria"`
	CnhVencimento                        *string `json:"cnh_vencimento"`
	TituloEleitoralSeleciona             *string `json:"titulo_eleitoral_seleciona"`
	TituloNumero                         *string `json:"titulo_numero"`
	TituloZona                           *string `json:"titulo_zona"`
	TituloSecao                          *string `json:"titulo_secao"`
	Ramal                                *int    `json:"ramal"`
	Coeficiente                          *string `json:"coeficiente"`
	MostrarNoQuadroKanban                *string `json:"mostrar_no_quadro_kanban"`
	ExibirColaboradorInmap               *string `json:"exibir_colaborador_inmap"`
	CorMapa                              *string `json:"cor_mapa"`
	RastreadorTipo                       *string `json:"rastreador_tipo"`
	Rastreador                           *string `json:"rastreador"`
	IdVeiculoPadrao                      *int    `json:"id_veiculo_padrao"`
	ObrigarMarcarQuilometragem           *string `json:"obrigar_marcar_quilometragem"`
	UltimaAtualizacao                    *string `json:"ultima_atualizacao"`
	Cep                                  *string `json:"cep"`
	Endereco                             *string `json:"endereco"`
	Numero                               *string `json:"numero"`
	Bairro                               *string `json:"bairro"`
	Complemento                          *string `json:"complemento"`
	Uf                                   *string `json:"uf"`
	Referencia                           *string `json:"referencia"`
	EstadoCivil                          *string `json:"estado_civil"`
	NomePai                              *string `json:"nome_pai"`
	NomeMae                              *string `json:"nome_mae"`
	NomeConjuge                          *string `json:"nome_conjuge"`
	CpfConjuge                           *string `json:"cpf_conjuge"`
	RgConjuge                            *string `json:"rg_conjuge"`
	DependentesIr                        *string `json:"dependentes_ir"`
	NumDependentes                       *string `json:"num_dependentes"`
	DepUmNome                            *string `json:"dep_um_nome"`
	DepUmRg                              *string `json:"dep_um_rg"`
	DepUmCpf                             *string `json:"dep_um_cpf"`
	DepDoisNome                          *string `json:"dep_dois_nome"`
	DepDoisRg                            *string `json:"dep_dois_rg"`
	DepDoisCpf                           *string `json:"dep_dois_cpf"`
	DepTresNome                          *string `json:"dep_tres_nome"`
	DepTresRg                            *string `json:"dep_tres_rg"`
	DepTresCpf                           *string `json:"dep_tres_cpf"`
	CorRaca                              *string `json:"cor_raca"`
	NumManequim                          *string `json:"num_manequim"`
	Camiseta                             *string `json:"camiseta"`
	PossuiDeficiencia                    *string `json:"possui_deficiencia"`
	TipoDeficiencia                      *string `json:"tipo_deficiencia"`
	GrauEscolaridade                     *string `json:"grau_escolaridade"`
	EstagioEscolaridade                  *string `json:"estagio_escolaridade"`
	PeriodoEscolaridade                  *string `json:"periodo_escolaridade"`
	Fone                                 *string `json:"fone"`
	FoneCelular                          *string `json:"fone_celular"`
	FoneEmergencia                       *string `json:"fone_emergencia"`
	FalarCom                             *string `json:"falar_com"`
	TelefoneComercial                    *string `json:"telefone_comercial"`
	Email                                *string `json:"email"`
	IdEmailSmtp                          *int    `json:"id_email_smtp"`
	AssinaturaEmail                      *string `json:"assinatura_email"`
	Salario                              *string `json:"salario"`
	IdContaSalario                       *int    `json:"id_conta_salario"`
	CodIntegracaoFolha                   *string `json:"cod_integracao_folha"`
	Banco                                *string `json:"banco"`
	Agencia                              *string `json:"agencia"`
	AgenciaDv                            *string `json:"agencia_dv"`
	Conta                                *string `json:"conta"`
	NumeroContaDv                        *string `json:"numero_conta_dv"`
	TipoChavePix                         *string `json:"tipo_chave_pix"`
	ChavePix                             *string `json:"chave_pix"`
	TipoRecebimento                      *string `json:"tipo_recebimento"`
	CamaraCentralizadora                 *string `json:"camara_centralizadora"`
	IdContaDecimo                        *int    `json:"id_conta_decimo"`
	RegraCentroRateio                    *string `json:"regra_centro_rateio"`
	IdCentroCustoCategoriaFiltro         *int    `json:"id_centro_custo_categoria_filtro"`
	IdCentroCustoCriterioRateio          *int    `json:"id_centro_custo_criterio_rateio"`
	IdCentroCustoRelCentroCustoCategoria *int    `json:"id_centro_custo_rel_centro_custo_categoria"`
	IntegracaoCalendario                 *string `json:"integracao_calendario"`
	EnviaTelegramOs                      *string `json:"envia_telegram_os"`
	TelegramChatIdFuncionario            *string `json:"telegram_chat_id_funcionario"`
	IdChatTelegramFuncionario            *string `json:"id_chat_telegram_funcionario"`
	IdSetorPadrao                        *int    `json:"id_setor_padrao"`
	ImgAssinatura                        *string `json:"img_assinatura"`
	DicaFormatoArquivo                   *string `json:"dica_formato_arquivo"`
	IdPerfilJornadaTrabalho              *int    `json:"id_perfil_jornada_trabalho"`
	MaximoOsDia                          *string `json:"maximo_os_dia"`
	PrjCustoHoraBase                     *string `json:"prj_custo_hora_base"`
	PrjCustoHoraAdicionais               *string `json:"prj_custo_hora_adicionais"`
}

type ColaboradoresContext struct {
	*basetable.Context[ColaboradoresModel]
	Funcionario                          *mapper.Field[string]
	FilialId                             *mapper.Field[int]
	Cidade                               *mapper.Field[int]
	IdConta                              *mapper.Field[int]
	EnviaEmailOs                         *mapper.Field[string]
	EnviaSmsOs                           *mapper.Field[string]
	FeriasColaborador                    *mapper.Field[string]
	Id                                   *mapper.Field[*int]
	Ativo                                *mapper.Field[*string]
	DataAdmissao                         *mapper.Field[*string]
	DataDemissao                         *mapper.Field[*string]
	DataNascimento                       *mapper.Field[*string]
	IdFuncao                             *mapper.Field[*int]
	IdDepartamento                       *mapper.Field[*int]
	UsuarioId                            *mapper.Field[*int]
	IdContaOld                           *mapper.Field[*string]
	IdContaDecimoOld                     *mapper.Field[*string]
	PercenMaxDescAreceber                *mapper.Field[*string]
	Obs                                  *mapper.Field[*string]
	CtpsSeleciona                        *mapper.Field[*string]
	CtpsNumero                           *mapper.Field[*string]
	CtpsSerie                            *mapper.Field[*string]
	CtpsDataEmissao                      *mapper.Field[*string]
	CtpsCidadeEmissao                    *mapper.Field[*int]
	CpfSeleciona                         *mapper.Field[*string]
	CpfCnpj                              *mapper.Field[*string]
	TipoDocumentoIdentificacaoCol        *mapper.Field[*string]
	PisSeleciona                         *mapper.Field[*string]
	PisNumero                            *mapper.Field[*string]
	PisData                              *mapper.Field[*string]
	RgSeleciona                          *mapper.Field[*string]
	IeIdentidade                         *mapper.Field[*string]
	RgOrgaoEmissor                       *mapper.Field[*string]
	RgDataEmissao                        *mapper.Field[*string]
	Nacionalidade                        *mapper.Field[*string]
	CnhSeleciona                         *mapper.Field[*string]
	CnhNumero                            *mapper.Field[*string]
	CnhCategoria                         *mapper.Field[*string]
	CnhVencimento                        *mapper.Field[*string]
	TituloEleitoralSeleciona             *mapper.Field[*string]
	TituloNumero                         *mapper.Field[*string]
	TituloZona                           *mapper.Field[*string]
	TituloSecao                          *mapper.Field[*string]
	Ramal                                *mapper.Field[*int]
	Coeficiente                          *mapper.Field[*string]
	MostrarNoQuadroKanban                *mapper.Field[*string]
	ExibirColaboradorInmap               *mapper.Field[*string]
	CorMapa                              *mapper.Field[*string]
	RastreadorTipo                       *mapper.Field[*string]
	Rastreador                           *mapper.Field[*string]
	IdVeiculoPadrao                      *mapper.Field[*int]
	ObrigarMarcarQuilometragem           *mapper.Field[*string]
	UltimaAtualizacao                    *mapper.Field[*string]
	Cep                                  *mapper.Field[*string]
	Endereco                             *mapper.Field[*string]
	Numero                               *mapper.Field[*string]
	Bairro                               *mapper.Field[*string]
	Complemento                          *mapper.Field[*string]
	Uf                                   *mapper.Field[*string]
	Referencia                           *mapper.Field[*string]
	EstadoCivil                          *mapper.Field[*string]
	NomePai                              *mapper.Field[*string]
	NomeMae                              *mapper.Field[*string]
	NomeConjuge                          *mapper.Field[*string]
	CpfConjuge                           *mapper.Field[*string]
	RgConjuge                            *mapper.Field[*string]
	DependentesIr                        *mapper.Field[*string]
	NumDependentes                       *mapper.Field[*string]
	DepUmNome                            *mapper.Field[*string]
	DepUmRg                              *mapper.Field[*string]
	DepUmCpf                             *mapper.Field[*string]
	DepDoisNome                          *mapper.Field[*string]
	DepDoisRg                            *mapper.Field[*string]
	DepDoisCpf                           *mapper.Field[*string]
	DepTresNome                          *mapper.Field[*string]
	DepTresRg                            *mapper.Field[*string]
	DepTresCpf                           *mapper.Field[*string]
	CorRaca                              *mapper.Field[*string]
	NumManequim                          *mapper.Field[*string]
	Camiseta                             *mapper.Field[*string]
	PossuiDeficiencia                    *mapper.Field[*string]
	TipoDeficiencia                      *mapper.Field[*string]
	GrauEscolaridade                     *mapper.Field[*string]
	EstagioEscolaridade                  *mapper.Field[*string]
	PeriodoEscolaridade                  *mapper.Field[*string]
	Fone                                 *mapper.Field[*string]
	FoneCelular                          *mapper.Field[*string]
	FoneEmergencia                       *mapper.Field[*string]
	FalarCom                             *mapper.Field[*string]
	TelefoneComercial                    *mapper.Field[*string]
	Email                                *mapper.Field[*string]
	IdEmailSmtp                          *mapper.Field[*int]
	AssinaturaEmail                      *mapper.Field[*string]
	Salario                              *mapper.Field[*string]
	IdContaSalario                       *mapper.Field[*int]
	CodIntegracaoFolha                   *mapper.Field[*string]
	Banco                                *mapper.Field[*string]
	Agencia                              *mapper.Field[*string]
	AgenciaDv                            *mapper.Field[*string]
	Conta                                *mapper.Field[*string]
	NumeroContaDv                        *mapper.Field[*string]
	TipoChavePix                         *mapper.Field[*string]
	ChavePix                             *mapper.Field[*string]
	TipoRecebimento                      *mapper.Field[*string]
	CamaraCentralizadora                 *mapper.Field[*string]
	IdContaDecimo                        *mapper.Field[*int]
	RegraCentroRateio                    *mapper.Field[*string]
	IdCentroCustoCategoriaFiltro         *mapper.Field[*int]
	IdCentroCustoCriterioRateio          *mapper.Field[*int]
	IdCentroCustoRelCentroCustoCategoria *mapper.Field[*int]
	IntegracaoCalendario                 *mapper.Field[*string]
	EnviaTelegramOs                      *mapper.Field[*string]
	TelegramChatIdFuncionario            *mapper.Field[*string]
	IdChatTelegramFuncionario            *mapper.Field[*string]
	IdSetorPadrao                        *mapper.Field[*int]
	ImgAssinatura                        *mapper.Field[*string]
	DicaFormatoArquivo                   *mapper.Field[*string]
	IdPerfilJornadaTrabalho              *mapper.Field[*int]
	MaximoOsDia                          *mapper.Field[*string]
	PrjCustoHoraBase                     *mapper.Field[*string]
	PrjCustoHoraAdicionais               *mapper.Field[*string]
}

func NewColaboradoresContext(manager interfaces.ISelectManager) (*ColaboradoresContext, error) {
	model := &ColaboradoresModel{}
	context := basetable.NewContext(colaboradoresTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append funcionarios fields: %w", err)
	}

	result := &ColaboradoresContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize funcionarios fields: %w", err)
	}
	return result, nil
}
