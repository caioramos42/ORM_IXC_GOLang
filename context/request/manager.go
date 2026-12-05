package request

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"orm_ixc_go/enums"
	"orm_ixc_go/interfaces"
)

type Manager struct {
	host   string
	token  string
	header http.Header
}

func (m *Manager) InsertTable(model interfaces.ITableModel) {
	m.host = fmt.Sprintf("%s/%s", m.host, model.GetTable())
}
func (m *Manager) InsertID(model interfaces.ITableModel) error {
	id, err := model.GetId()
	if err == nil {
		return fmt.Errorf("Erro ao inserir id na url: %s", err)
	}
	m.host = fmt.Sprintf("%s/%d", m.host, id)
	return nil
}
func (m *Manager) InsertBody(model interfaces.ITableModel) error {
	_, err := model.ToJson()
	if err != nil {
		return err
	}
	return nil
}

func (m *Manager) MakeRequest(method enums.Actions, model interfaces.ITableModel) (*http.Request, error) {
	if method.Action != "" {
		m.header["ixcsoft"] = []string{method.Action}
	}
	var req *http.Request
	var err error

	switch method {
	case enums.LIST:
		m.InsertTable(model)
		m.InsertBody(model)
		req, err = http.NewRequest(method.Method, m.host, nil)
		if err != nil {
			return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
		}

	case enums.EDIT:
		m.InsertTable(model)
		err = m.InsertID(model)
		err = m.InsertBody(model)
		req, err = http.NewRequest(method.Method, m.host, nil)
		if err != nil {
			return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
		}

	case enums.INSERT:
		m.InsertTable(model)
		m.InsertID(model)
		m.InsertBody(model)
		req, err = http.NewRequest(method.Method, m.host, nil)
		if err != nil {
			return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
		}
	case enums.DELETE:
		m.InsertTable(model)
		m.InsertID(model)
		req, err = http.NewRequest(method.Method, m.host, nil)
		if err != nil {
			return req, fmt.Errorf("Erro ao listar usuarios: %s", err)
		}
	}
	return req, fmt.Errorf("Metodo invalido")
}

func NewManager(
	host string,
	token string,
) *Manager {
	formated_host := fmt.Sprintf("https://{%s}/webservice/v1/", host)
	base64Token := base64.StdEncoding.EncodeToString([]byte(token))
	formated_header_token := fmt.Sprintf("Basic %s", base64Token)
	formated_header := map[string][]string{
		"Authorization": {formated_header_token},
		"Content-Type":  {"application/json"},
	}
	return &Manager{
		host:   formated_host,
		token:  token,
		header: formated_header,
	}
}
