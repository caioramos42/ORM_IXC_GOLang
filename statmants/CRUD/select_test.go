package crud

import (
	"encoding/json"
	"errors"
	"testing"

	contextmodels "orm_ixc_go/context/contextModels"
	"orm_ixc_go/enums"
	"orm_ixc_go/model/basetable"
	"orm_ixc_go/model/searchUtils"
	"orm_ixc_go/statmants/mappers"
)

type selectTestModel struct {
	ID int `json:"id"`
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
