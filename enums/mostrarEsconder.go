package enums

type MostrarEsconderEnum string

const(
	Mostrar MostrarEsconderEnum = "M"
	Esconder MostrarEsconderEnum = "E"
)

func (m MostrarEsconderEnum)String() string{
	return string(m)
}