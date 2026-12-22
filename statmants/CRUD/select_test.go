package crud

import (
	"encoding/json"
	"errors"
	"testing"

	contextmodels "github.com/caioramos42/ORM_IXC_GOLang/context/contextModels"
	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/model/basetable"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	"github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
)

type selectTestModel struct {
	ID int `json:"id"`
}

type innerSourceModel struct {
	ID     int `json:"id"`
	JoinID int `json:"join_id"`
	inners map[string]any
}

func (m *innerSourceModel) AddInnerFields(table string, fields map[string]any) {
	if m.inners == nil {
		m.inners = make(map[string]any, len(fields))
	}
	for name, value := range fields {
		m.inners[table+"."+name] = value
	}
}

func (m innerSourceModel) InnerFields() map[string]any {
	return m.inners
}

type innerTargetModel struct {
	SourceID int  `json:"source_id"`
	Active   bool `json:"active"`
}

type selectTestManager struct {
	selectFunc func(*searchUtils.SearchModel) ([]json.RawMessage, error)
}

func (m *selectTestManager) Select(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
	return m.selectFunc(search)
}

func TestSelectBuildsSearchAndExecutesThroughContext(t *testing.T) {
	manager := &selectTestManager{}
	context := basetable.NewContext("cliente", &selectTestModel{}, manager)
	var executedSearch *searchUtils.SearchModel
	manager.selectFunc = func(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
		executedSearch = search
		return []json.RawMessage{json.RawMessage(`{"id":7}`)}, nil
	}

	results, err := Select(context).
		Where(
			mappers.NewField("id", 0).Equals(7),
			mappers.NewField("ativo", false).Equals(true),
		).
		Limit(25).
		Page(2).
		OrderBy("id", enums.DESC).
		Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(results) != 1 || results[0].ID != 7 {
		t.Fatalf("Execute() = %#v; want one result with ID 7", results)
	}
	if executedSearch == nil {
		t.Fatal("SelectByFilter was not called")
	}
	if got, want := executedSearch.SearchField, "cliente.id"; got != want {
		t.Errorf("SearchField = %q; want %q", got, want)
	}
	if got, want := executedSearch.SortName, "cliente.id"; got != want {
		t.Errorf("SortName = %q; want %q", got, want)
	}
	if got, want := executedSearch.SortOrder, string(enums.DESC); got != want {
		t.Errorf("SortOrder = %q; want %q", got, want)
	}
	if got, want := executedSearch.Amount, 25; got != want {
		t.Errorf("Amount = %d; want %d", got, want)
	}
	if got, want := executedSearch.Page, 2; got != want {
		t.Errorf("Page = %d; want %d", got, want)
	}
	if got, want := len(executedSearch.GridParams), 1; got != want {
		t.Fatalf("GridParams count = %d; want %d", got, want)
	}

	gridJSON, err := executedSearch.GridParams[0].ToJson()
	if err != nil {
		t.Fatalf("GridParam.ToJson() error = %v", err)
	}
	if got, want := string(gridJSON), `{"TB":"cliente.ativo","OP":"=","C":"AND","P":"true"}`; got != want {
		t.Errorf("GridParam JSON = %s; want %s", got, want)
	}
}

func TestSelectRequiresWhereAndConfiguredManager(t *testing.T) {
	context := basetable.NewContext("cliente", &selectTestModel{}, nil)

	if _, err := Select(context).Execute(); err == nil {
		t.Fatal("Execute() without Where should return an error")
	}

	_, err := Select(context).
		Where(mappers.NewField("id", 0).Equals(7)).
		Execute()
	if err == nil {
		t.Fatal("Execute() without a configured executor should return an error")
	}
}

func TestSelectReturnsExecutorError(t *testing.T) {
	manager := &selectTestManager{}
	context := basetable.NewContext("cliente", &selectTestModel{}, manager)
	wantErr := errors.New("request failed")
	manager.selectFunc = func(*searchUtils.SearchModel) ([]json.RawMessage, error) {
		return nil, wantErr
	}

	_, err := Select(context).
		Where(mappers.NewField("id", 0).Equals(7)).
		Execute()
	if !errors.Is(err, wantErr) {
		t.Errorf("Execute() error = %v; want %v", err, wantErr)
	}
}

func TestSelectAcceptsMotivoDeInclusaoContext(t *testing.T) {
	context, err := contextmodels.NewMotivoDeInclusaoContext(&selectTestManager{
		selectFunc: func(*searchUtils.SearchModel) ([]json.RawMessage, error) {
			return nil, nil
		},
	})
	if err != nil {
		t.Fatalf("NewMotivoDeInclusaoContext() error = %v", err)
	}

	search, err := Select(context).Where(context.Id.Equals(1)).Search()
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if got, want := search.SearchField, "cliente_contrato_motivo_inclusao.id"; got != want {
		t.Errorf("SearchField = %q; want %q", got, want)
	}
}

func TestSelectEncodesBetweenAsIXCGridParameter(t *testing.T) {
	manager := &selectTestManager{
		selectFunc: func(*searchUtils.SearchModel) ([]json.RawMessage, error) {
			return nil, nil
		},
	}

	context := basetable.NewContext("cliente", &selectTestModel{}, manager)

	search, err := Select(context).
		Where(mappers.NewField("id", 0).Between(1, 5)).
		Search()
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if got, want := search.SearchField, "cliente.id"; got != want {
		t.Errorf("SearchField = %q; want %q", got, want)
	}
	if got, want := search.Oper, enums.MORETHAN; got != want {
		t.Errorf("Oper = %q; want %q", got, want)
	}
	if got, want := search.Query, "0"; got != want {
		t.Errorf("Query = %q; want %q", got, want)
	}
	if got, want := len(search.GridParams), 1; got != want {
		t.Fatalf("GridParams count = %d; want %d", got, want)
	}
	gridJSON, err := search.GridParams[0].ToJson()
	if err != nil {
		t.Fatalf("GridParam.ToJson() error = %v", err)
	}
	if got, want := string(gridJSON), `{"TB":"cliente.id","OP":"BE","C":"AND","P":"1","P2":"5"}`; got != want {
		t.Errorf("GridParam JSON = %s; want %s", got, want)
	}
}

func TestInnerSearchesTargetAndFiltersSourceRows(t *testing.T) {
	manager := &selectTestManager{}
	manager.selectFunc = func(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
		switch search.Table {
		case "source":
			return []json.RawMessage{
				json.RawMessage(`{"id":1,"join_id":11}`),
				json.RawMessage(`{"id":2,"join_id":22}`),
				json.RawMessage(`{"id":3,"join_id":33}`),
			}, nil
		case "target":
			if got, want := search.SearchField, "target.source_id"; got != want {
				t.Errorf("target SearchField = %q; want %q", got, want)
			}
			if got, want := search.Oper, enums.IN; got != want {
				t.Errorf("target operator = %q; want %q", got, want)
			}
			if got, want := search.Query, "11,22,33"; got != want {
				t.Errorf("target query = %q; want %q", got, want)
			}
			if got, want := len(search.GridParams), 1; got != want {
				t.Fatalf("target GridParams count = %d; want %d", got, want)
			}
			gridJSON, err := search.GridParams[0].ToJson()
			if err != nil {
				t.Fatalf("target GridParam.ToJson() error = %v", err)
			}
			if got, want := string(gridJSON), `{"TB":"target.active","OP":"=","C":"AND","P":"true"}`; got != want {
				t.Errorf("target join filter = %s; want %s", got, want)
			}
			return []json.RawMessage{
				json.RawMessage(`{"source_id":22,"active":true}`),
			}, nil
		default:
			t.Fatalf("unexpected search table %q", search.Table)
			return nil, nil
		}
	}

	source := basetable.NewContext("source", &innerSourceModel{}, manager)
	target := basetable.NewContext("target", &innerTargetModel{}, manager)
	on := mappers.NewInner(
		mappers.NewField("join_id", 0),
		mappers.NewField("source_id", 0),
	)

	results, err := Select(source).
		Where(mappers.NewField("id", 0).Equals(1)).
		Inner(target, on, mappers.NewField("active", false).Equals(true)).
		Execute()
	if err != nil {
		t.Fatalf("Execute() with Inner error = %v", err)
	}
	if len(results) != 1 || results[0].ID != 2 {
		t.Fatalf("Inner results = %#v; want source row with ID 2", results)
	}
	innerFields := results[0].InnerFields()
	if got, want := innerFields["target.source_id"], json.Number("22"); got != want {
		t.Errorf("inner source id = %#v; want %q", got, want)
	}
	if got, want := innerFields["target.active"], true; got != want {
		t.Errorf("inner active = %#v; want %v", got, want)
	}
}

func TestInnerAllowsSelfJoinLikePythonORM(t *testing.T) {
	manager := &selectTestManager{}
	context := basetable.NewContext("login", &selectTestModel{}, manager)
	calls := 0
	manager.selectFunc = func(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
		calls++
		if calls == 1 {
			return []json.RawMessage{
				json.RawMessage(`{"id":37}`),
				json.RawMessage(`{"id":54}`),
			}, nil
		}
		if got, want := search.Table, "login"; got != want {
			t.Errorf("self-join table = %q; want %q", got, want)
		}
		if got, want := search.SearchField, "login.id"; got != want {
			t.Errorf("self-join search field = %q; want %q", got, want)
		}
		if got, want := search.Query, "37,54"; got != want {
			t.Errorf("self-join query = %q; want %q", got, want)
		}
		if got, want := len(search.GridParams), 1; got != want {
			t.Fatalf("self-join grid params = %d; want %d", got, want)
		}
		return []json.RawMessage{json.RawMessage(`{"id":37}`)}, nil
	}

	results, err := Select(context).
		Where(mappers.NewField("id", 0).MoreThan(0)).
		Inner(
			context,
			mappers.NewInner(mappers.NewField("id", 0), mappers.NewField("id", 0)),
			mappers.NewField("id", 0).Equals(37),
		).
		Execute()
	if err != nil {
		t.Fatalf("Execute() with self Inner error = %v", err)
	}
	if calls != 2 {
		t.Fatalf("manager calls = %d; want source and target search", calls)
	}
	if len(results) != 1 || results[0].ID != 37 {
		t.Fatalf("self-join results = %#v; want only ID 37", results)
	}
}
