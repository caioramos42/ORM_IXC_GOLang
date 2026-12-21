package assunto

type PrioridadeParaoEnum string

type PrioridadePadraoEnum = PrioridadeParaoEnum

const (
	BAIXA   PrioridadeParaoEnum = "B"
	NORMAL  PrioridadeParaoEnum = "N"
	ALTA    PrioridadeParaoEnum = "A"
	CRITICA PrioridadeParaoEnum = "C"
)

func (p PrioridadeParaoEnum) String() string {
	return string(p)
}
