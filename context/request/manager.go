package request

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"orm_ixc_go/enums"
	"orm_ixc_go/model/basetable"
)

type Manager struct{
	host	string
	token	string
	header	http.Header	
}

func (m *Manager) InsertTable(context basetable.BaseTableModel){
	m.host = fmt.Sprintf("%s/%s", m.host, context.GetTable())
}
func (m *Manager) InsertID(context basetable.BaseTableModel) error{
	id, err := context.GetId()
	if err == nil{
		return fmt.Errorf("Erro ao inserir id na url: %s", err)
	}
	m.host = fmt.Sprintf("%s/%d", m.host, id)
	return nil
}
func (m *Manager) InsertBody(context basetable.BaseTableModel) error{
	json, err := context.ToJson()
	if err != nil{
		return err
	}
	m
	return nil
}

func (m *Manager) MakeRequest(method enums.Actions, context basetable.BaseTableModel) (*http.Request, error){
	if method.Action != ""{
		m.header["ixcsoft"] = []string{method.Action}
	}
	var req *http.Request
	var err error 

	switch method{
		case enums.LIST:
			m.InsertTable(context)
			m.InsertBody(context)
			req, err = http.NewRequest(method.Method, m.host, nil)
			if err != nil{
				return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
			}

		case enums.EDIT:
			m.InsertTable(context)
			err = m.InsertID(context)
			err = m.InsertBody(context)
			req, err = http.NewRequest(method.Method, m.host, nil)
			if err != nil{
				return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
			}

		case enums.INSERT:
			m.InsertTable(context)
			m.InsertID(context)
			m.InsertBody(context)
			req, err = http.NewRequest(method.Method, m.host, nil)
			if err != nil{
				return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
			}
		case enums.DELETE:
			m.InsertTable(context)
			m.InsertID(context)
			req, err = http.NewRequest(method.Method, m.host, nil)
			if err != nil{
				return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
			}
	}
	return req, fmt.Errorf("Metodo invalido")
}

func NewManager(
	host string,
	token string,
)*Manager{
	formated_host := fmt.Sprintf("https://{%s}/webservice/v1/", host)
	base64Token := base64.StdEncoding.EncodeToString([]byte(token))
	formated_header_token := fmt.Sprintf("Basic %s" , base64Token)
	formated_header := map[string][]string{
		"Authorization": {formated_header_token},
		"Content-Type": {"application/json"},
	}
	return &Manager{
		host:				formated_host,
		token:				token,
		header:				formated_header,
	}
}
