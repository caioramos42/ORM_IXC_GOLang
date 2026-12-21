package assunto

type EnerecoPadraoEnum string

type EnderecoPadraoEnum = EnerecoPadraoEnum

const (
	CLIENTE_ENDERECO         EnerecoPadraoEnum = "C"
	LOGIN                    EnerecoPadraoEnum = "L"
	CONTRATO                 EnerecoPadraoEnum = "CC"
	MANUAL                   EnerecoPadraoEnum = "M"
	ESTRUTURA_ENERECO_PADRAO EnerecoPadraoEnum = "E"
)

func (e EnerecoPadraoEnum) String() string {
	return string(e)
}
