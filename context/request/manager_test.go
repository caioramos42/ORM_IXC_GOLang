package request

import (
	"encoding/base64"
	"encoding/json"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
)

type managerTestContext struct {
	table string
}

func (c managerTestContext) GetTable() string {
	return c.table
}

func TestManagerSelectSendsIXCRequestAndPaginates(t *testing.T) {
	var pages []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Method, http.MethodPost; got != want {
			t.Errorf("request method = %q; want %q", got, want)
		}
		if got, want := r.URL.Path, "/webservice/v1/cliente"; got != want {
			t.Errorf("request path = %q; want %q", got, want)
		}
		if got, want := r.Header.Get("Authorization"), "Basic "+base64.StdEncoding.EncodeToString([]byte("token")); got != want {
			t.Errorf("Authorization = %q; want %q", got, want)
		}
		if got, want := r.Header.Get("ixcsoft"), "listar"; got != want {
			t.Errorf("ixcsoft = %q; want %q", got, want)
		}

		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request body: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var page string
		if err := json.Unmarshal(payload["page"], &page); err != nil {
			t.Errorf("decode page: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		pageNumber, err := strconv.Atoi(page)
		if err != nil {
			t.Errorf("page = %q is invalid: %v", page, err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		pages = append(pages, pageNumber)

		var gridParams string
		if err := json.Unmarshal(payload["grid_param"], &gridParams); err != nil {
			t.Errorf("grid_param should be a JSON string: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var decodedGridParams []map[string]interface{}
		if err := json.Unmarshal([]byte(gridParams), &decodedGridParams); err != nil {
			t.Errorf("decode grid_param list: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if len(decodedGridParams) != 1 || decodedGridParams[0]["TB"] != "cliente.ativo" {
			t.Errorf("grid_param = %v; want one filter for cliente.ativo", decodedGridParams)
		}

		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"total":     "2",
			"registros": []map[string]int{{"id": pageNumber}},
		})
	}))
	defer server.Close()

	manager := NewManager(server.URL, "token")
	search := searchUtils.NewSearchModel(
		"id",
		[]interface{}{0},
		enums.MORETHAN,
		managerTestContext{table: "cliente"},
		"id",
		9999,
		1,
		enums.ASC,
		nil,
	)
	search.AppendGridParams(*searchUtils.NewGridParam("cliente.ativo", enums.EQUALS, true, enums.AND, nil))

	records, err := manager.Select(search)
	if err != nil {
		t.Fatalf("Select() error = %v", err)
	}
	if got, want := pages, []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("requested pages = %v; want %v", got, want)
	}
	if got, want := len(records), 2; got != want {
		t.Fatalf("Select() returned %d records; want %d", got, want)
	}
}

func TestManagerSelectReturnsHTTPStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "IXC unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	manager := NewManager(server.URL, "token")
	search := searchUtils.NewSearchModel(
		"id",
		[]interface{}{1},
		enums.EQUALS,
		managerTestContext{table: "cliente"},
		"",
		10,
		1,
		enums.ASC,
		nil,
	)
	if _, err := manager.Select(search); err == nil {
		t.Fatal("Select() expected an HTTP status error")
	}
}
