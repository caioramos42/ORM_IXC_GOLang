package assunto

type TipoAtivo string

const (
	SIM_TIPO TipoAtivo = "S"
	NAO_TIPO TipoAtivo = "N"
)

type AtivoEnum = TipoAtivo

func (t TipoAtivo) String() string {
	return string(t)
}
