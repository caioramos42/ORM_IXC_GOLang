package contextmodels

import (
	"fmt"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	mapper "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

const radacctTable = "radacct"

type RadacctModel struct {
	Radacctid            string  `json:"radacctid"`
	Acctsessionid        string  `json:"acctsessionid"`
	Acctuniqueid         string  `json:"acctuniqueid"`
	Username             string  `json:"username"`
	Groupname            string  `json:"groupname"`
	Nasipaddress         string  `json:"nasipaddress"`
	Calledstationid      string  `json:"calledstationid"`
	Callingstationid     string  `json:"callingstationid"`
	Acctterminatecause   string  `json:"acctterminatecause"`
	Framedipaddress      string  `json:"framedipaddress"`
	Acctstartdelay       string  `json:"acctstartdelay"`
	Acctstopdelay        string  `json:"acctstopdelay"`
	Realm                *string `json:"realm"`
	Nasipv6address       *string `json:"nasipv6address"`
	Nasportid            *string `json:"nasportid"`
	Nasporttype          *string `json:"nasporttype"`
	Acctstarttime        *string `json:"acctstarttime"`
	Acctstoptime         *string `json:"acctstoptime"`
	Acctsessiontime      *string `json:"acctsessiontime"`
	Acctauthentic        *string `json:"acctauthentic"`
	ConnectinfoStart     *string `json:"connectinfo_start"`
	ConnectinfoStop      *string `json:"connectinfo_stop"`
	Acctinputoctets      *string `json:"acctinputoctets"`
	Acctoutputoctets     *string `json:"acctoutputoctets"`
	Servicetype          *string `json:"servicetype"`
	Framedprotocol       *string `json:"framedprotocol"`
	Xascendsessionsvrkey *string `json:"xascendsessionsvrkey"`
	Acctupdatetime       *string `json:"acctupdatetime"`
	Acctinterval         *string `json:"acctinterval"`
	Framedipv6prefix     *string `json:"framedipv6prefix"`
	Delegatedipv6prefix  *string `json:"delegatedipv6prefix"`
}

type RadacctContext struct {
	*basetable.Context[RadacctModel]
	Radacctid            *mapper.Field[string]
	Acctsessionid        *mapper.Field[string]
	Acctuniqueid         *mapper.Field[string]
	Username             *mapper.Field[string]
	Groupname            *mapper.Field[string]
	Nasipaddress         *mapper.Field[string]
	Calledstationid      *mapper.Field[string]
	Callingstationid     *mapper.Field[string]
	Acctterminatecause   *mapper.Field[string]
	Framedipaddress      *mapper.Field[string]
	Acctstartdelay       *mapper.Field[string]
	Acctstopdelay        *mapper.Field[string]
	Realm                *mapper.Field[*string]
	Nasipv6address       *mapper.Field[*string]
	Nasportid            *mapper.Field[*string]
	Nasporttype          *mapper.Field[*string]
	Acctstarttime        *mapper.Field[*string]
	Acctstoptime         *mapper.Field[*string]
	Acctsessiontime      *mapper.Field[*string]
	Acctauthentic        *mapper.Field[*string]
	ConnectinfoStart     *mapper.Field[*string]
	ConnectinfoStop      *mapper.Field[*string]
	Acctinputoctets      *mapper.Field[*string]
	Acctoutputoctets     *mapper.Field[*string]
	Servicetype          *mapper.Field[*string]
	Framedprotocol       *mapper.Field[*string]
	Xascendsessionsvrkey *mapper.Field[*string]
	Acctupdatetime       *mapper.Field[*string]
	Acctinterval         *mapper.Field[*string]
	Framedipv6prefix     *mapper.Field[*string]
	Delegatedipv6prefix  *mapper.Field[*string]
}

func NewRadacctContext(manager interfaces.ISelectManager) (*RadacctContext, error) {
	model := &RadacctModel{}
	context := basetable.NewContext(radacctTable, model, manager)
	if err := context.AppendFields(); err != nil {
		return nil, fmt.Errorf("append radacct fields: %w", err)
	}

	result := &RadacctContext{Context: context}
	if err := mapper.InitializeFields(model, result); err != nil {
		return nil, fmt.Errorf("initialize radacct fields: %w", err)
	}
	return result, nil
}
