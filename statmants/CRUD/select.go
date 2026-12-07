package crud

import (
	"fmt"
	"strings"
	"orm_ixc_go/enums"
	"orm_ixc_go/interfaces"
	"orm_ixc_go/model/searchUtils"
)

type SelectContext[T any] interface {
	interfaces.IContextModel
	Get() *T
	SelectByFilter(*searchUtils.SearchModel) ([]T, error)
}

type SelectModel[T any] struct {
	Context SelectContext[T]
	search  *searchUtils.SearchModel
	err     error
}

func Select[T any](context SelectContext[T]) *SelectModel[T] {
	return &SelectModel[T]{Context: context}
}

func (s *SelectModel[T]) Where(conditions ...*searchUtils.SearchModel) *SelectModel[T] {
	if s.err != nil {
		return s
	}
	if len(conditions) == 0 {
		s.err = fmt.Errorf("where requires at least one condition")
		return s
	}
	if s.Context == nil {
		s.err = fmt.Errorf("select context cannot be nil")
		return s
	}
	if conditions[0] == nil {
		s.err = fmt.Errorf("where condition cannot be nil")
		return s
	}

	table := s.Context.GetTable()
	search := *conditions[0]
	search.GridParams = append([]searchUtils.GridParam(nil), conditions[0].GridParams...)
	search.Table = table
	search.SearchField = qualifyField(table, search.SearchField)
	search.SortName = qualifyField(table, search.SortName)
	if search.SortName == "" {
		search.SortName = qualifyField(table, "id")
	}
	if search.Amount <= 0 {
		search.Amount = 9999
	}
	if search.Page <= 0 {
		search.Page = 1
	}
	if contextModel, ok := any(s.Context).(interfaces.IContextModel); ok {
		search.ContextModel = contextModel
	}

	betweenCount := 0
	for _, condition := range conditions {
		if condition != nil && (condition.Oper == enums.BETWEEN || condition.Oper == enums.NOTBETWEEN) {
			betweenCount++
		}
	}
	if betweenCount > 1 {
		s.err = fmt.Errorf("IXC allows at most one BETWEEN condition per search")
		return s
	}
	if search.Oper == enums.BETWEEN || search.Oper == enums.NOTBETWEEN {
		between := search
		search.SearchField = qualifyField(table, "id")
		search.Query = "0"
		search.Oper = enums.MORETHAN
		search.SecondParameter = nil
		search.AppendGridParams(*searchUtils.NewGridParam(
			between.SearchField,
			between.Oper,
			between.Query,
			enums.AND,
			between.SecondParameter,
		))
	}

	for _, condition := range conditions[1:] {
		if condition == nil {
			s.err = fmt.Errorf("where condition cannot be nil")
			return s
		}
		search.AppendGridParams(*searchUtils.NewGridParam(
			qualifyField(table, condition.SearchField),
			condition.Oper,
			condition.Query,
			enums.AND,
			condition.SecondParameter,
		))
	}

	s.search = &search
	return s
}

func (s *SelectModel[T]) Limit(amount int) *SelectModel[T] {
	if amount <= 0 {
		s.err = fmt.Errorf("limit must be greater than zero")
		return s
	}
	if s.search != nil {
		s.search.Amount = amount
	}
	return s
}

func (s *SelectModel[T]) Page(page int) *SelectModel[T] {
	if page <= 0 {
		s.err = fmt.Errorf("page must be greater than zero")
		return s
	}
	if s.search != nil {
		s.search.Page = page
	}
	return s
}

func (s *SelectModel[T]) OrderBy(field string, direction enums.Order) *SelectModel[T] {
	if direction != enums.ASC && direction != enums.DESC {
		s.err = fmt.Errorf("invalid sort direction %q", direction)
		return s
	}
	if s.search != nil {
		if strings.TrimSpace(field) == "" {
			s.err = fmt.Errorf("order by field cannot be empty")
			return s
		}
		s.search.SortName = qualifyField(s.Context.GetTable(), field)
		s.search.SortOrder = string(direction)
	}
	return s
}

func (s *SelectModel[T]) Search() (*searchUtils.SearchModel, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.search == nil {
		return nil, fmt.Errorf("no search conditions: call Where before Search or Execute")
	}
	search := *s.search
	search.GridParams = append([]searchUtils.GridParam(nil), s.search.GridParams...)
	return &search, nil
}

func (s *SelectModel[T]) Execute() ([]T, error) {
	search, err := s.Search()
	if err != nil {
		return nil, err
	}
	if s.Context == nil {
		return nil, fmt.Errorf("select context cannot be nil")
	}
	return s.Context.SelectByFilter(search)
}

func qualifyField(table, field string) string {
	field = strings.TrimSpace(field)
	if table == "" || field == "" || strings.HasPrefix(field, table+".") {
		return field
	}
	return table + "." + field
}
