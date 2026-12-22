package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const setorTable = "empresa_setor"

type SetorModel struct {
	Ativo                      string  `json:"ativo"`
	Setor                      string  `json:"setor"`
	Id                         *int    `json:"id"`
	Cor                        *string `json:"cor"`
	IdDepto                    *int    `json:"id_depto"`
	RecebeTelegramSetor        *string `json:"recebe_telegram_setor"`
	TokenBotTelegramSetor      *string `json:"token_bot_telegram_setor"`
	EmpresaSetorChatidTelegram *string `json:"empresa_setor_chatid_telegram"`
}

type SetorContext struct {
	*basetable.Context[SetorModel]
	Ativo                      *mapper.Field[string]
	Setor                      *mapper.Field[string]
	Id                         *mapper.Field[*int]
	Cor                        *mapper.Field[*string]
	IdDepto                    *mapper.Field[*int]
	RecebeTelegramSetor        *mapper.Field[*string]
	TokenBotTelegramSetor      *mapper.Field[*string]
	EmpresaSetorChatidTelegram *mapper.Field[*string]
}

func NewSetorContext(manager interfaces.ISelectManager) (*SetorContext, error) {
	model := &SetorModel{}
	context := basetable.NewContext(setorTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append empresa_setor fields: %w", err)
	}

	result := &SetorContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize empresa_setor fields: %w", err)
	}
	return result, nil
}
