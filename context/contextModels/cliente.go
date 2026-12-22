package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const clienteTable = "cliente"

type ClienteModel struct {
	Id                              *int    `json:"id"`
	Razao                           string  `json:"razao"`
	Endereco                        string  `json:"endereco"`
	Numero                          string  `json:"numero"`
	Bairro                          string  `json:"bairro"`
	Cidade                          int     `json:"cidade"`
	DicaImpostoRetidoCliente        string  `json:"dica_imposto_retido_cliente"`
	Ativo                           string  `json:"ativo"`
	IdTipoCliente                   *int    `json:"id_tipo_cliente"`
	TipoClienteScm                  *string `json:"tipo_cliente_scm"`
	TipoEnteGovernamental           *string `json:"tipo_ente_governamental"`
	Pais                            *string `json:"pais"`
	TipoPessoa                      string  `json:"tipo_pessoa"`
	RegimeFiscalCol                 *string `json:"regime_fiscal_col"`
	NomeSocial                      *string `json:"nome_social"`
	Fantasia                        *string `json:"fantasia"`
	TipoDocumentoIdentificacao      *string `json:"tipo_documento_identificacao"`
	CnpjCpf                         *string `json:"cnpj_cpf"`
	IeIdentidade                    *string `json:"ie_identidade"`
	ContribuinteIcms                *string `json:"contribuinte_icms"`
	ContribuinteIcmsAlert           *string `json:"contribuinte_icms_alert"`
	RgOrgaoEmissor                  *string `json:"rg_orgao_emissor"`
	Nacionalidade                   *string `json:"nacionalidade"`
	CidadeNaturalidade              *int    `json:"cidade_naturalidade"`
	EstadoNascimento                *int    `json:"estado_nascimento"`
	DataNascimento                  *string `json:"data_nascimento"`
	Sexo                            *string `json:"Sexo"`
	Profissao                       *string `json:"profissao"`
	EstadoCivil                     *string `json:"estado_civil"`
	InscricaoMunicipal              *string `json:"inscricao_municipal"`
	Isuf                            *string `json:"isuf"`
	TipoAssinante                   *string `json:"tipo_assinante"`
	FilialId                        *int    `json:"filial_id"`
	FiltraFilial                    *string `json:"filtra_filial"`
	Idx                             *string `json:"idx"`
	DataCadastro                    *string `json:"data_cadastro"`
	AtivoSerasa                     *string `json:"ativo_serasa"`
	ConvertClienteForn              *string `json:"convert_cliente_forn"`
	AtualizarCadastroGalaxPay       *string `json:"atualizar_cadastro_galaxPay"`
	GrauSatisfacao                  *string `json:"grau_satisfacao"`
	IdCondominio                    *int    `json:"id_condominio"`
	Bloco                           *string `json:"bloco"`
	Apartamento                     *string `json:"apartamento"`
	Cep                             *string `json:"cep"`
	Cif                             *string `json:"cif"`
	Complemento                     *string `json:"complemento"`
	Uf                              *int    `json:"uf"`
	Referencia                      *string `json:"referencia"`
	Moradia                         *string `json:"moradia"`
	TipoLocalidade                  string  `json:"tipo_localidade"`
	Latitude                        *string `json:"latitude"`
	Longitude                       *string `json:"longitude"`
	CepCob                          *string `json:"cep_cob"`
	EnderecoCob                     *string `json:"endereco_cob"`
	NumeroCob                       *string `json:"numero_cob"`
	BairroCob                       *string `json:"bairro_cob"`
	CidadeCob                       *int    `json:"cidade_cob"`
	ComplementoCob                  *string `json:"complemento_cob"`
	ReferenciaCob                   *string `json:"referencia_cob"`
	UfCob                           *string `json:"uf_cob"`
	Fone                            *string `json:"fone"`
	TelefoneComercial               *string `json:"telefone_comercial"`
	Ramal                           *string `json:"ramal"`
	IdOperadoraCelular              *int    `json:"id_operadora_celular"`
	TelefoneCelular                 *string `json:"telefone_celular"`
	Whatsapp                        *string `json:"whatsapp"`
	Email                           *string `json:"email"`
	Contato                         *string `json:"contato"`
	Website                         *string `json:"website"`
	Skype                           *string `json:"skype"`
	Facebook                        *string `json:"facebook"`
	HotsiteEmail                    *string `json:"hotsite_email"`
	Senha                           *string `json:"senha"`
	AcessoAutomaticoCentral         *string `json:"acesso_automatico_central"`
	AlterarSenhaPrimeiroAcesso      *string `json:"alterar_senha_primeiro_acesso"`
	SenhaHotsiteMd5                 *string `json:"senha_hotsite_md5"`
	HotsiteAcesso                   *string `json:"hotsite_acesso"`
	Crm                             *string `json:"crm"`
	IdSegmento                      *int    `json:"id_segmento"`
	IdCandatoTipo                   *int    `json:"id_candato_tipo"`
	IdCampanha                      *int    `json:"id_campanha"`
	IdConcorrente                   *int    `json:"id_concorrente"`
	IdPerfil                        *int    `json:"id_perfil"`
	Responsavel                     *int    `json:"responsavel"`
	IndicadoPor                     *int    `json:"indicado_por"`
	CadastradoViaViabilidade        *string `json:"cadastrado_via_viabilidade"`
	StatusProspeccao                *string `json:"status_prospeccao"`
	CrmDataNovo                     *string `json:"crm_data_novo"`
	CrmDataSondagem                 *string `json:"crm_data_sondagem"`
	CrmDataApresentando             *string `json:"crm_data_apresentando"`
	CrmDataNegociando               *string `json:"crm_data_negociando"`
	CrmDataVencemos                 *string `json:"crm_data_vencemos"`
	CrmDataPerdemos                 *string `json:"crm_data_perdemos"`
	CrmDataAbortamos                *string `json:"crm_data_abortamos"`
	CrmDataSemPortaDisponivel       *string `json:"crm_data_sem_porta_disponivel"`
	CrmDataSemViabilidade           *string `json:"crm_data_sem_viabilidade"`
	PipeIdOrganizacao               *string `json:"pipe_id_organizacao"`
	FotoCartao                      *string `json:"foto_cartao"`
	ParticipaCobranca               *string `json:"participa_cobranca"`
	NumDiasCob                      *string `json:"num_dias_cob"`
	ParticipaPreCobranca            *string `json:"participa_pre_cobranca"`
	CobEnviaEmail                   *string `json:"cob_envia_email"`
	CobEnviaSms                     *string `json:"cob_envia_sms"`
	FieldsetMensagemAtencaoReguaCrm *string `json:"fieldset_mensagem_atencao_regua_crm"`
	IdConta                         *int    `json:"id_conta"`
	CondPagamento                   *int    `json:"cond_pagamento"`
	IdVendedor                      *int    `json:"id_vendedor"`
	TabelaPreco                     *int    `json:"tabela_preco"`
	DebAutomatico                   *string `json:"deb_automatico"`
	DebAgencia                      *string `json:"deb_agencia"`
	DebConta                        *string `json:"deb_conta"`
	CodigoOperacao                  *string `json:"codigo_operacao"`
	TipoPessoaTitularConta          *string `json:"tipo_pessoa_titular_conta"`
	CnpjCpfTitularConta             *string `json:"cnpj_cpf_titular_conta"`
	UltimaAtualizacao               *string `json:"ultima_atualizacao"`
	ReguaCobrancaConsidera          *string `json:"regua_cobranca_considera"`
	ReguaCobrancaWpp                *string `json:"regua_cobranca_wpp"`
	ReguaCobrancaNotificacao        *string `json:"regua_cobranca_notificacao"`
	FieldsetMensagemAtencaoRegua    *string `json:"fieldset_mensagem_atencao_regua"`
	NomePai                         *string `json:"nome_pai"`
	CpfPai                          *string `json:"cpf_pai"`
	IdentidadePai                   *string `json:"identidade_pai"`
	NascimentoPai                   *string `json:"nascimento_pai"`
	NomeMae                         *string `json:"nome_mae"`
	CpfMae                          *string `json:"cpf_mae"`
	IdentidadeMae                   *string `json:"identidade_mae"`
	NascimentoMae                   *string `json:"nascimento_mae"`
	QuantidadeDependentes           *string `json:"quantidade_dependentes"`
	NomeConjuge                     *string `json:"nome_conjuge"`
	FoneConjuge                     *string `json:"fone_conjuge"`
	CpfConjuge                      *string `json:"cpf_conjuge"`
	RgConjuge                       *string `json:"rg_conjuge"`
	DataNascimentoConjuge           *string `json:"data_nascimento_conjuge"`
	NomeContador                    *string `json:"nome_contador"`
	TelefoneContador                *string `json:"telefone_contador"`
	OrgaoPublico                    *string `json:"orgao_publico"`
	Im                              *string `json:"im"`
	NomeRepresentante1              *string `json:"nome_representante_1"`
	CpfRepresentante1               *string `json:"cpf_representante_1"`
	IdentidadeRepresentante1        *string `json:"identidade_representante_1"`
	NomeRepresentante2              *string `json:"nome_representante_2"`
	CpfRepresentante2               *string `json:"cpf_representante_2"`
	IdentidadeRepresentante2        *string `json:"identidade_representante_2"`
	EmpEmpresa                      *string `json:"emp_empresa"`
	EmpCnpj                         *string `json:"emp_cnpj"`
	EmpCep                          *string `json:"emp_cep"`
	EmpEndereco                     *string `json:"emp_endereco"`
	EmpCidade                       *string `json:"emp_cidade"`
	EmpFone                         *string `json:"emp_fone"`
	EmpCargo                        *string `json:"emp_cargo"`
	EmpRemuneracao                  *string `json:"emp_remuneracao"`
	EmpDataAdmissao                 *string `json:"emp_data_admissao"`
	IssClassificacaoPadrao          string  `json:"iss_classificacao_padrao"`
	PisRetem                        *string `json:"pis_retem"`
	CofinsRetem                     *string `json:"cofins_retem"`
	CsllRetem                       *string `json:"csll_retem"`
	IrrfRetem                       *string `json:"irrf_retem"`
	DescontoIrrfValorInferior       *string `json:"desconto_irrf_valor_inferior"`
	InssRetem                       *string `json:"inss_retem"`
	CliDescontaIssRetidoTotal       *string `json:"cli_desconta_iss_retido_total"`
	PercentualReducao               *string `json:"percentual_reducao"`
	RefComEmpresa1                  *string `json:"ref_com_empresa1"`
	RefComFone1                     *string `json:"ref_com_fone1"`
	RefComEmpresa2                  *string `json:"ref_com_empresa2"`
	RefComFone2                     *string `json:"ref_com_fone2"`
	RefPesNome1                     *string `json:"ref_pes_nome1"`
	RefPesFone1                     *string `json:"ref_pes_fone1"`
	RefPesNome2                     *string `json:"ref_pes_nome2"`
	RefPesFone2                     *string `json:"ref_pes_fone2"`
	Obs                             *string `json:"obs"`
	Alerta                          *string `json:"alerta"`
}

type ClienteContext struct {
	*basetable.Context[ClienteModel]
	Id                              *mapper.Field[*int]
	Razao                           *mapper.Field[string]
	Endereco                        *mapper.Field[string]
	Numero                          *mapper.Field[string]
	Bairro                          *mapper.Field[string]
	Cidade                          *mapper.Field[int]
	DicaImpostoRetidoCliente        *mapper.Field[string]
	Ativo                           *mapper.Field[string]
	IdTipoCliente                   *mapper.Field[*int]
	TipoClienteScm                  *mapper.Field[*string]
	TipoEnteGovernamental           *mapper.Field[*string]
	Pais                            *mapper.Field[*string]
	TipoPessoa                      *mapper.Field[string]
	RegimeFiscalCol                 *mapper.Field[*string]
	NomeSocial                      *mapper.Field[*string]
	Fantasia                        *mapper.Field[*string]
	TipoDocumentoIdentificacao      *mapper.Field[*string]
	CnpjCpf                         *mapper.Field[*string]
	IeIdentidade                    *mapper.Field[*string]
	ContribuinteIcms                *mapper.Field[*string]
	ContribuinteIcmsAlert           *mapper.Field[*string]
	RgOrgaoEmissor                  *mapper.Field[*string]
	Nacionalidade                   *mapper.Field[*string]
	CidadeNaturalidade              *mapper.Field[*int]
	EstadoNascimento                *mapper.Field[*int]
	DataNascimento                  *mapper.Field[*string]
	Sexo                            *mapper.Field[*string]
	Profissao                       *mapper.Field[*string]
	EstadoCivil                     *mapper.Field[*string]
	InscricaoMunicipal              *mapper.Field[*string]
	Isuf                            *mapper.Field[*string]
	TipoAssinante                   *mapper.Field[*string]
	FilialId                        *mapper.Field[*int]
	FiltraFilial                    *mapper.Field[*string]
	Idx                             *mapper.Field[*string]
	DataCadastro                    *mapper.Field[*string]
	AtivoSerasa                     *mapper.Field[*string]
	ConvertClienteForn              *mapper.Field[*string]
	AtualizarCadastroGalaxPay       *mapper.Field[*string]
	GrauSatisfacao                  *mapper.Field[*string]
	IdCondominio                    *mapper.Field[*int]
	Bloco                           *mapper.Field[*string]
	Apartamento                     *mapper.Field[*string]
	Cep                             *mapper.Field[*string]
	Cif                             *mapper.Field[*string]
	Complemento                     *mapper.Field[*string]
	Uf                              *mapper.Field[*int]
	Referencia                      *mapper.Field[*string]
	Moradia                         *mapper.Field[*string]
	TipoLocalidade                  *mapper.Field[string]
	Latitude                        *mapper.Field[*string]
	Longitude                       *mapper.Field[*string]
	CepCob                          *mapper.Field[*string]
	EnderecoCob                     *mapper.Field[*string]
	NumeroCob                       *mapper.Field[*string]
	BairroCob                       *mapper.Field[*string]
	CidadeCob                       *mapper.Field[*int]
	ComplementoCob                  *mapper.Field[*string]
	ReferenciaCob                   *mapper.Field[*string]
	UfCob                           *mapper.Field[*string]
	Fone                            *mapper.Field[*string]
	TelefoneComercial               *mapper.Field[*string]
	Ramal                           *mapper.Field[*string]
	IdOperadoraCelular              *mapper.Field[*int]
	TelefoneCelular                 *mapper.Field[*string]
	Whatsapp                        *mapper.Field[*string]
	Email                           *mapper.Field[*string]
	Contato                         *mapper.Field[*string]
	Website                         *mapper.Field[*string]
	Skype                           *mapper.Field[*string]
	Facebook                        *mapper.Field[*string]
	HotsiteEmail                    *mapper.Field[*string]
	Senha                           *mapper.Field[*string]
	AcessoAutomaticoCentral         *mapper.Field[*string]
	AlterarSenhaPrimeiroAcesso      *mapper.Field[*string]
	SenhaHotsiteMd5                 *mapper.Field[*string]
	HotsiteAcesso                   *mapper.Field[*string]
	Crm                             *mapper.Field[*string]
	IdSegmento                      *mapper.Field[*int]
	IdCandatoTipo                   *mapper.Field[*int]
	IdCampanha                      *mapper.Field[*int]
	IdConcorrente                   *mapper.Field[*int]
	IdPerfil                        *mapper.Field[*int]
	Responsavel                     *mapper.Field[*int]
	IndicadoPor                     *mapper.Field[*int]
	CadastradoViaViabilidade        *mapper.Field[*string]
	StatusProspeccao                *mapper.Field[*string]
	CrmDataNovo                     *mapper.Field[*string]
	CrmDataSondagem                 *mapper.Field[*string]
	CrmDataApresentando             *mapper.Field[*string]
	CrmDataNegociando               *mapper.Field[*string]
	CrmDataVencemos                 *mapper.Field[*string]
	CrmDataPerdemos                 *mapper.Field[*string]
	CrmDataAbortamos                *mapper.Field[*string]
	CrmDataSemPortaDisponivel       *mapper.Field[*string]
	CrmDataSemViabilidade           *mapper.Field[*string]
	PipeIdOrganizacao               *mapper.Field[*string]
	FotoCartao                      *mapper.Field[*string]
	ParticipaCobranca               *mapper.Field[*string]
	NumDiasCob                      *mapper.Field[*string]
	ParticipaPreCobranca            *mapper.Field[*string]
	CobEnviaEmail                   *mapper.Field[*string]
	CobEnviaSms                     *mapper.Field[*string]
	FieldsetMensagemAtencaoReguaCrm *mapper.Field[*string]
	IdConta                         *mapper.Field[*int]
	CondPagamento                   *mapper.Field[*int]
	IdVendedor                      *mapper.Field[*int]
	TabelaPreco                     *mapper.Field[*int]
	DebAutomatico                   *mapper.Field[*string]
	DebAgencia                      *mapper.Field[*string]
	DebConta                        *mapper.Field[*string]
	CodigoOperacao                  *mapper.Field[*string]
	TipoPessoaTitularConta          *mapper.Field[*string]
	CnpjCpfTitularConta             *mapper.Field[*string]
	UltimaAtualizacao               *mapper.Field[*string]
	ReguaCobrancaConsidera          *mapper.Field[*string]
	ReguaCobrancaWpp                *mapper.Field[*string]
	ReguaCobrancaNotificacao        *mapper.Field[*string]
	FieldsetMensagemAtencaoRegua    *mapper.Field[*string]
	NomePai                         *mapper.Field[*string]
	CpfPai                          *mapper.Field[*string]
	IdentidadePai                   *mapper.Field[*string]
	NascimentoPai                   *mapper.Field[*string]
	NomeMae                         *mapper.Field[*string]
	CpfMae                          *mapper.Field[*string]
	IdentidadeMae                   *mapper.Field[*string]
	NascimentoMae                   *mapper.Field[*string]
	QuantidadeDependentes           *mapper.Field[*string]
	NomeConjuge                     *mapper.Field[*string]
	FoneConjuge                     *mapper.Field[*string]
	CpfConjuge                      *mapper.Field[*string]
	RgConjuge                       *mapper.Field[*string]
	DataNascimentoConjuge           *mapper.Field[*string]
	NomeContador                    *mapper.Field[*string]
	TelefoneContador                *mapper.Field[*string]
	OrgaoPublico                    *mapper.Field[*string]
	Im                              *mapper.Field[*string]
	NomeRepresentante1              *mapper.Field[*string]
	CpfRepresentante1               *mapper.Field[*string]
	IdentidadeRepresentante1        *mapper.Field[*string]
	NomeRepresentante2              *mapper.Field[*string]
	CpfRepresentante2               *mapper.Field[*string]
	IdentidadeRepresentante2        *mapper.Field[*string]
	EmpEmpresa                      *mapper.Field[*string]
	EmpCnpj                         *mapper.Field[*string]
	EmpCep                          *mapper.Field[*string]
	EmpEndereco                     *mapper.Field[*string]
	EmpCidade                       *mapper.Field[*string]
	EmpFone                         *mapper.Field[*string]
	EmpCargo                        *mapper.Field[*string]
	EmpRemuneracao                  *mapper.Field[*string]
	EmpDataAdmissao                 *mapper.Field[*string]
	IssClassificacaoPadrao          *mapper.Field[string]
	PisRetem                        *mapper.Field[*string]
	CofinsRetem                     *mapper.Field[*string]
	CsllRetem                       *mapper.Field[*string]
	IrrfRetem                       *mapper.Field[*string]
	DescontoIrrfValorInferior       *mapper.Field[*string]
	InssRetem                       *mapper.Field[*string]
	CliDescontaIssRetidoTotal       *mapper.Field[*string]
	PercentualReducao               *mapper.Field[*string]
	RefComEmpresa1                  *mapper.Field[*string]
	RefComFone1                     *mapper.Field[*string]
	RefComEmpresa2                  *mapper.Field[*string]
	RefComFone2                     *mapper.Field[*string]
	RefPesNome1                     *mapper.Field[*string]
	RefPesFone1                     *mapper.Field[*string]
	RefPesNome2                     *mapper.Field[*string]
	RefPesFone2                     *mapper.Field[*string]
	Obs                             *mapper.Field[*string]
	Alerta                          *mapper.Field[*string]
}

func NewClienteContext(manager interfaces.ISelectManager) (*ClienteContext, error) {
	model := &ClienteModel{}
	context := basetable.NewContext(clienteTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append cliente fields: %w", err)
	}

	result := &ClienteContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize cliente fields: %w", err)
	}
	return result, nil
}
