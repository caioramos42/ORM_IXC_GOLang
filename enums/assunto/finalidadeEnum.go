package assunto

type FinalidadeEnum string

const(
	ORDEM_DE_SERVICO FinalidadeEnum = "OS"
	ATENDIMENTO FinalidadeEnum = "AT"
	AMBOS_F FinalidadeEnum = "AM"
)

func (f FinalidadeEnum) String() string{
	return string(f)
}