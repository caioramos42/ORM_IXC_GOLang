package assunto

type TipoEnum string

const(
	CLIENTE_TIPO TipoEnum = "C"
	ESTRUTURA_TIPO TipoEnum= "E"
	AMBOS_TIPO TipoEnum = "A"
)

func (t TipoEnum) String() string{
	return string(t)
}