package crud

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	"github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

type mutationFakeManager struct {
	selects  []*searchUtils.SearchModel
	rows     []json.RawMessage
	inserted []byte
	updated  map[string][]byte
	deleted  []string
	err      error
}

func (m *mutationFakeManager) Select(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
	m.selects = append(m.selects, search)
	return m.rows, m.err
}
func (m *mutationFakeManager) InsertRecord(_ string, body []byte) error {
	m.inserted = append([]byte(nil), body...)
	return m.err
}
func (m *mutationFakeManager) UpdateRecord(_ string, id string, body []byte) error {
	if m.updated == nil {
		m.updated = map[string][]byte{}
	}
	m.updated[id] = append([]byte(nil), body...)
	return m.err
}
func (m *mutationFakeManager) DeleteRecord(_ string, id string) error {
	m.deleted = append(m.deleted, id)
	return m.err
}

type mutationRecord struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Active *bool  `json:"active,omitempty"`
}

func TestInsertValuesCallsManagerWithStructBody(t *testing.T) {
	manager := &mutationFakeManager{}
	ctx := basetable.NewContext("cliente", &mutationRecord{}, manager)
	if err := Insert(ctx).Values(mutationRecord{ID: 8, Name: "Ana"}).Execute(); err != nil {
		t.Fatal(err)
	}
	var got mutationRecord
	if err := json.Unmarshal(manager.inserted, &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 8 || got.Name != "Ana" {
		t.Fatalf("insert body = %s", manager.inserted)
	}
}

func TestUpdateSelectsWhereAndUpdatesEachSelectedID(t *testing.T) {
	manager := &mutationFakeManager{rows: []json.RawMessage{json.RawMessage(`{"id":"7","name":"old"}`), json.RawMessage(`{"id":"9","name":"old"}`)}}
	ctx := basetable.NewContext("cliente", &mutationRecord{}, manager)
	count, err := Update(ctx).Where(mappers.NewField("name", "").Equals("old")).Values(mutationRecord{Name: "new"}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || len(manager.selects) != 1 || len(manager.updated) != 2 {
		t.Fatalf("count=%d selects=%d updated=%v", count, len(manager.selects), manager.updated)
	}
	if got, want := manager.selects[0].SearchField, "cliente.name"; got != want {
		t.Errorf("filter field=%q want %q", got, want)
	}
	for _, id := range []string{"7", "9"} {
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(manager.updated[id], &payload); err != nil {
			t.Fatal(err)
		}
		if string(payload["name"]) != `"new"` || string(payload["id"]) != `"`+id+`"` {
			t.Errorf("payload for %s = %s", id, manager.updated[id])
		}
		if _, exists := payload["active"]; exists {
			t.Errorf("nil pointer field should be omitted: %s", manager.updated[id])
		}
	}
}

func TestUpdatePointerCanSetZeroValue(t *testing.T) {
	manager := &mutationFakeManager{rows: []json.RawMessage{json.RawMessage(`{"id":7}`)}}
	ctx := basetable.NewContext("cliente", &mutationRecord{}, manager)
	no := false
	_, err := Update(ctx).Where(mappers.NewField("id", 0).Equals(7)).Values(mutationRecord{Active: &no}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(manager.updated["7"], &payload); err != nil {
		t.Fatal(err)
	}
	if string(payload["active"]) != "false" {
		t.Fatalf("payload = %s", manager.updated["7"])
	}
}

func TestDeleteSelectsWhereAndDeletesEachSelectedID(t *testing.T) {
	manager := &mutationFakeManager{rows: []json.RawMessage{json.RawMessage(`{"id":4}`), json.RawMessage(`{"id":5}`)}}
	ctx := basetable.NewContext("cliente", &mutationRecord{}, manager)
	count, err := Delete(ctx).Where(mappers.NewField("active", false).Equals(false)).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || !reflect.DeepEqual(manager.deleted, []string{"4", "5"}) {
		t.Fatalf("count=%d deleted=%v", count, manager.deleted)
	}
	if len(manager.selects) != 1 || manager.selects[0].SearchField != "cliente.active" {
		t.Fatalf("selects=%v", manager.selects)
	}
}

func TestMutationsReturnSelectErrorWithoutMutation(t *testing.T) {
	wantErr := errors.New("select failed")
	manager := &mutationFakeManager{err: wantErr}
	ctx := basetable.NewContext("cliente", &mutationRecord{}, manager)
	if _, err := Delete(ctx).Where(mappers.NewField("id", 0).Equals(1)).Execute(); !errors.Is(err, wantErr) {
		t.Fatalf("Delete error=%v", err)
	}
	if len(manager.deleted) != 0 {
		t.Fatalf("deleted despite select error: %v", manager.deleted)
	}
}

func TestManagerMutationRequestsAgainstLocalServer(t *testing.T) {
	type gotRequest struct{ method, path, action, body string }
	var requests []gotRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if r.Body != nil {
			body, _ = ioReadAll(r.Body)
		}
		requests = append(requests, gotRequest{r.Method, r.URL.Path, r.Header.Get("ixcsoft"), string(body)})
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	m := request.NewManager(server.URL, "token")
	if err := m.InsertRecord("cliente", []byte(`{"name":"Ana"}`)); err != nil {
		t.Fatal(err)
	}
	if err := m.UpdateRecord("cliente", "7", []byte(`{"id":"7","name":"Ana"}`)); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteRecord("cliente", "7"); err != nil {
		t.Fatal(err)
	}
	want := []gotRequest{{http.MethodPost, "/webservice/v1/cliente", "incluir", `{"name":"Ana"}`}, {http.MethodPut, "/webservice/v1/cliente/7", "alterar", `{"id":"7","name":"Ana"}`}, {http.MethodDelete, "/webservice/v1/cliente/7", "excluir", ""}}
	if !reflect.DeepEqual(requests, want) {
		t.Fatalf("requests = %#v; want %#v", requests, want)
	}
	_ = enums.LIST
}

func ioReadAll(r interface{ Read([]byte) (int, error) }) ([]byte, error) {
	var out []byte
	buf := make([]byte, 512)
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if err != nil {
			if err.Error() == "EOF" {
				return out, nil
			}
			return out, err
		}
	}
}
