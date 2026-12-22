package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const cidadeTable = "cidade"

type CidadeModel struct {
	Origem                      string  `json:"origem"`
	Nome                        string  `json:"nome"`
	Uf                          int     `json:"uf"`
	CodIbge                     string  `json:"cod_ibge"`
	Id                          *int    `json:"id"`
	Regiao                      *string `json:"regiao"`
	CodSiafi                    *string `json:"cod_siafi"`
	CodCidadeNfseForquilhinhaSc *string `json:"cod_cidade_nfse_forquilhinha_sc"`
	Codigo                      *string `json:"codigo"`
}

type CidadeContext struct {
	*basetable.Context[CidadeModel]
	Origem                      *mapper.Field[string]
	Nome                        *mapper.Field[string]
	Uf                          *mapper.Field[int]
	CodIbge                     *mapper.Field[string]
	Id                          *mapper.Field[*int]
	Regiao                      *mapper.Field[*string]
	CodSiafi                    *mapper.Field[*string]
	CodCidadeNfseForquilhinhaSc *mapper.Field[*string]
	Codigo                      *mapper.Field[*string]
}

func NewCidadeContext(manager interfaces.ISelectManager) (*CidadeContext, error) {
	model := &CidadeModel{}
	context := basetable.NewContext(cidadeTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append cidade fields: %w", err)
	}

	result := &CidadeContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize cidade fields: %w", err)
	}
	return result, nil
}
