package request

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	//"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type Manager struct {
	host    string
	baseURL string
	token   string
	header  http.Header
	client  *http.Client
}

var _ interfaces.IRecordManager = (*Manager)(nil)

type listResponse struct {
	Total   json.RawMessage   `json:"total"`
	Records []json.RawMessage `json:"registros"`
}

func (m *Manager) Select(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
	if m == nil {
		return nil, fmt.Errorf("manager cannot be nil")
	}
	if search == nil {
		return nil, fmt.Errorf("search model cannot be nil")
	}
	table := search.GetTable()
	if table == "" {
		return nil, fmt.Errorf("search table cannot be empty")
	}

	page := search.Page
	if page <= 0 {
		page = 1
	}
	amount := search.Amount
	if amount <= 0 {
		amount = 9999
	}
	paginateAll := amount == 9999

	var allRecords []json.RawMessage
	for {
		pageSearch := *search
		pageSearch.Table = table
		pageSearch.Page = page
		pageSearch.Amount = amount

		body, err := pageSearch.ToJson()
		if err != nil {
			return nil, fmt.Errorf("encode IXC search request: %w", err)
		}

		endpoint := strings.TrimRight(m.baseURL, "/") + "/" + url.PathEscape(table)
		request, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("create IXC search request: %w", err)
		}
		request.Header = m.header.Clone()
		if request.Header == nil {
			request.Header = make(http.Header)
		}
		request.Header.Set("ixcsoft", string(enums.LIST.Action))

		// log.Printf(
		// 	"IXC request: method=%s url=%s ixcsoft=%q content-type=%q body=%s",
		// 	request.Method,
		// 	request.URL.String(),
		// 	request.Header.Get("ixcsoft"),
		// 	request.Header.Get("Content-Type"),
		// 	body,
		// )

		client := m.client
		if client == nil {
			client = http.DefaultClient
		}
		response, err := client.Do(request)
		if err != nil {
			return nil, fmt.Errorf("send IXC search request: %w", err)
		}

		responseBody, readErr := io.ReadAll(response.Body)
		closeErr := response.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read IXC search response: %w", readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close IXC search response: %w", closeErr)
		}
		if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("IXC search returned HTTP %d", response.StatusCode)
		}

		var result listResponse
		if err := json.Unmarshal(responseBody, &result); err != nil {
			contentType := response.Header.Get("Content-Type")
			preview := strings.TrimSpace(string(responseBody))
			if len(preview) > 240 {
				preview = preview[:240] + "..."
			}
			return nil, fmt.Errorf(
				"decode IXC search response from %s (HTTP %d, content-type %q): %w; response starts with %q",
				endpoint,
				response.StatusCode,
				contentType,
				err,
				preview,
			)
		}
		allRecords = append(allRecords, result.Records...)
		if !paginateAll || len(result.Records) == 0 {
			break
		}

		total, hasTotal, err := parseTotal(result.Total)
		if err != nil {
			return nil, err
		}
		if hasTotal && len(allRecords) >= total {
			break
		}
		if !hasTotal && len(result.Records) < amount {
			break
		}
		page++
	}

	return allRecords, nil
}

func parseTotal(raw json.RawMessage) (int, bool, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false, nil
	}
	var total int
	if err := json.Unmarshal(raw, &total); err == nil {
		return total, true, nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		total, err = strconv.Atoi(value)
		if err == nil {
			return total, true, nil
		}
	}
	return 0, false, fmt.Errorf("IXC search response has an invalid total value")
}

func (m *Manager) InsertRecord(table string, body []byte) error {
	return m.mutate(http.MethodPost, "incluir", table, "", body)
}

func (m *Manager) UpdateRecord(table string, id string, body []byte) error {
	return m.mutate(http.MethodPut, "alterar", table, id, body)
}

func (m *Manager) DeleteRecord(table string, id string) error {
	return m.mutate(http.MethodDelete, "excluir", table, id, nil)
}

func (m *Manager) mutate(method, action, table, id string, body []byte) error {
	if m == nil {
		return fmt.Errorf("manager cannot be nil")
	}
	table = strings.TrimSpace(table)
	if table == "" {
		return fmt.Errorf("table cannot be empty")
	}
	if (method == http.MethodPut || method == http.MethodDelete) && strings.TrimSpace(id) == "" {
		return fmt.Errorf("record id cannot be empty")
	}
	endpoint := strings.TrimRight(m.baseURL, "/") + "/" + url.PathEscape(table)
	if id != "" {
		endpoint += "/" + url.PathEscape(id)
	}
	req, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create IXC mutation request: %w", err)
	}
	req.Header = m.header.Clone()
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set("ixcsoft", action)
	client := m.client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send IXC %s request: %w", strings.ToLower(method), err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read IXC mutation response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("IXC %s returned HTTP %d: %s", strings.ToLower(method), response.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	return nil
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
	formattedHost := strings.TrimRight(host, "/")
	if !strings.Contains(formattedHost, "://") {
		formattedHost = "https://" + formattedHost
	}
	if !strings.HasSuffix(formattedHost, "/webservice/v1") {
		formattedHost += "/webservice/v1"
	}
	base64Token := base64.StdEncoding.EncodeToString([]byte(token))
	header := make(http.Header)
	header.Set("Authorization", fmt.Sprintf("Basic %s", base64Token))
	header.Set("Content-Type", "application/json")
	header.Set("Accept", "application/json")
	return &Manager{
		host:    formattedHost,
		baseURL: formattedHost,
		token:   token,
		header:  header,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}
