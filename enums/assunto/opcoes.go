package assunto

type LayoutImpressaoEnum string

const (
	AssistenciaInternetRadio       LayoutImpressaoEnum = "1"
	AssistenciaInternetFibraOptica LayoutImpressaoEnum = "2"
	InstalacaoInternetRadio        LayoutImpressaoEnum = "3"
	InstalacaoInternetFibraOptica  LayoutImpressaoEnum = "4"
	ServicoManutencao              LayoutImpressaoEnum = "5"
	ChamadoTecnico                 LayoutImpressaoEnum = "6"
	OrdemServicoSimples            LayoutImpressaoEnum = "7"
	OrdemServicoSimplesModelo2     LayoutImpressaoEnum = "8"
	AssistenciaModelo2             LayoutImpressaoEnum = "9"
	OrdemServicoInstalacaoModelo2  LayoutImpressaoEnum = "10"
	InstalacaoInternetRadioModelo2 LayoutImpressaoEnum = "11"
	OrdemServicoFibra              LayoutImpressaoEnum = "12"
)

func (l LayoutImpressaoEnum) String() string {
	return string(l)
}

type PermiteAbrirClienteAtrasoEnum string

const (
	PermiteAbrirClienteAtrasoSim    PermiteAbrirClienteAtrasoEnum = "S"
	PermiteAbrirClienteAtrasoNao    PermiteAbrirClienteAtrasoEnum = "N"
	PermiteAbrirClienteAtrasoPadrao PermiteAbrirClienteAtrasoEnum = "P"
)

func (p PermiteAbrirClienteAtrasoEnum) String() string {
	return string(p)
}

type TipoComissaoEnum string

const (
	TipoComissaoFixa    TipoComissaoEnum = "F"
	TipoComissaoPorHora TipoComissaoEnum = "H"
)

func (t TipoComissaoEnum) String() string {
	return string(t)
}

type SlaApenasDiasUteisEnum string

const (
	SlaApenasDiasUteisSim    SlaApenasDiasUteisEnum = "S"
	SlaApenasDiasUteisNao    SlaApenasDiasUteisEnum = "N"
	SlaApenasDiasUteisPadrao SlaApenasDiasUteisEnum = "P"
)

func (s SlaApenasDiasUteisEnum) String() string {
	return string(s)
}

type ConsiderarSlaEnum string

const (
	ConsiderarSlaAbertura    ConsiderarSlaEnum = "AB"
	ConsiderarSlaAgendamento ConsiderarSlaEnum = "AG"
)

func (c ConsiderarSlaEnum) String() string {
	return string(c)
}

type MostrarChecklistAnaliseRiscoEnum string

const (
	ChecklistAnaliseRiscoInicio MostrarChecklistAnaliseRiscoEnum = "i"
	ChecklistAnaliseRiscoFim    MostrarChecklistAnaliseRiscoEnum = "F"
	ChecklistAnaliseRiscoNao    MostrarChecklistAnaliseRiscoEnum = "N"
)

func (m MostrarChecklistAnaliseRiscoEnum) String() string {
	return string(m)
}

type WizServiceMobileEnviarSMSDeslocamentoEnum string

const (
	WizServiceMobileNaoNotificar WizServiceMobileEnviarSMSDeslocamentoEnum = "N"
	WizServiceMobilePorSMS       WizServiceMobileEnviarSMSDeslocamentoEnum = "S"
	WizServiceMobileWhatsApp     WizServiceMobileEnviarSMSDeslocamentoEnum = "O"
)

func (w WizServiceMobileEnviarSMSDeslocamentoEnum) String() string {
	return string(w)
}
