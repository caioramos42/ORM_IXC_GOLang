package crud

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/caioramos42/ORM_IXC_GOLang/enums"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
	inner "github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils/searchInterfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/utils"
)

type SelectContext[T any] interface {
	interfaces.IContextModel
	Get() *T
	SelectByFilter(*searchUtils.SearchModel) ([]T, error)
}

type InnerSelectContext interface {
	inner.Context
	SelectRawByFilter(*searchUtils.SearchModel) ([]json.RawMessage, error)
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
	search.GridParams = append([]interfaces.IGridParams(nil), conditions[0].GridParams...)
	search.Inners = append([]inner.Clause(nil), conditions[0].Inners...)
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

func (s *SelectModel[T]) Inner(ctx inner.Context, on inner.Clause, where interfaces.ISearchModel) *SelectModel[T] {
	if s.err != nil {
		return s
	}
	if s.search == nil {
		s.err = fmt.Errorf("inner requires search conditions: call Where first")
		return s
	}
	if ctx == nil {
		s.err = fmt.Errorf("inner context cannot be nil")
		return s
	}
	if on == nil {
		s.err = fmt.Errorf("inner clause cannot be nil")
		return s
	}
	if _, _, err := on.InnerClause(); err != nil {
		s.err = err
		return s
	}
	if _, ok := ctx.(InnerSelectContext); !ok {
		s.err = fmt.Errorf("inner context for table %q must support raw searches", ctx.GetTable())
		return s
	}
	sourceTable := s.Context.GetTable()
	targetTable := ctx.GetTable()
	if targetTable == "" {
		s.err = fmt.Errorf("inner context table cannot be empty")
		return s
	}
	sourceField, targetField, err := on.InnerClause()
	if err != nil {
		s.err = err
		return s
	}
	if err := validateInnerFieldTable(sourceTable, sourceField, "source"); err != nil {
		s.err = err
		return s
	}
	if err := validateInnerFieldTable(targetTable, targetField, "target"); err != nil {
		s.err = err
		return s
	}
	s.search.Inner(ctx, on, where)
	return s
}

func validateInnerFieldTable(table, field, role string) error {
	if table == "" || field == "" {
		return nil
	}
	if separator := strings.LastIndex(field, "."); separator >= 0 && field[:separator] != table {
		return fmt.Errorf("inner %s field %q does not belong to table %q", role, field, table)
	}
	return nil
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
	search.GridParams = append([]interfaces.IGridParams(nil), s.search.GridParams...)
	search.Inners = append([]inner.Clause(nil), s.search.Inners...)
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
	results, err := s.Context.SelectByFilter(search)
	if err != nil {
		return nil, err
	}
	for _, clause := range search.Inners {
		results, err = s.executeInner(results, search, clause)
		if err != nil {
			return nil, err
		}
	}
	return results, nil
}

func qualifyField(table, field string) string {
	field = strings.TrimSpace(field)
	if table == "" || field == "" || strings.HasPrefix(field, table+".") {
		return field
	}
	return table + "." + field
}

func (s *SelectModel[T]) executeInner(rows []T, sourceSearch *searchUtils.SearchModel, clause inner.Clause) ([]T, error) {
	if isNil(clause) {
		return nil, fmt.Errorf("inner clause cannot be nil")
	}
	sourceField, targetField, err := clause.InnerClause()
	if err != nil {
		return nil, fmt.Errorf("read inner join fields: %w", err)
	}
	if len(rows) == 0 {
		return []T{}, nil
	}

	targetContext, ok := clause.GetContext().(InnerSelectContext)
	if !ok || isNil(targetContext) {
		return nil, fmt.Errorf("inner context must support raw searches")
	}
	targetTable := targetContext.GetTable()
	if targetTable == "" {
		return nil, fmt.Errorf("inner context table cannot be empty")
	}

	values := make([]string, 0, len(rows))
	sourceKeys := make(map[string]struct{}, len(rows))
	for rowIndex, row := range rows {
		value, found, err := readRecordField(row, sourceField)
		if err != nil {
			return nil, fmt.Errorf("read source join field %q from row %d: %w", sourceField, rowIndex, err)
		}
		if !found {
			continue
		}
		key := normalizeJoinValue(value)
		if _, exists := sourceKeys[key]; exists {
			continue
		}
		sourceKeys[key] = struct{}{}
		values = append(values, quoteIXCInValue(utils.ToString(value)))
	}
	if len(values) == 0 {
		return []T{}, nil
	}

	targetSearch, err := buildInnerSearch(
		sourceSearch,
		clause.GetQuery(),
		targetContext,
		targetField,
		strings.Join(values, ","),
	)
	if err != nil {
		return nil, err
	}
	targetRows, err := targetContext.SelectRawByFilter(targetSearch)
	if err != nil {
		return nil, fmt.Errorf("search inner table %q: %w", targetTable, err)
	}

	matchedRows := make(map[string][]map[string]any, len(targetRows))
	for rowIndex, targetRow := range targetRows {
		value, found, err := readJSONField(targetRow, targetField)
		if err != nil {
			return nil, fmt.Errorf("read target join field %q from row %d: %w", targetField, rowIndex, err)
		}
		if found {
			fields, err := readJSONRecord(targetRow)
			if err != nil {
				return nil, fmt.Errorf("read target row %d for inner export: %w", rowIndex, err)
			}
			matchedRows[normalizeJoinValue(value)] = append(matchedRows[normalizeJoinValue(value)], fields)
		}
	}

	filtered := make([]T, 0, len(rows))
	for rowIndex, row := range rows {
		value, found, err := readRecordField(row, sourceField)
		if err != nil {
			return nil, fmt.Errorf("read source join field %q from row %d: %w", sourceField, rowIndex, err)
		}
		if !found {
			continue
		}
		matches := matchedRows[normalizeJoinValue(value)]
		if len(matches) > 0 {
			if appender, ok := any(&row).(interface {
				AddInnerFields(table string, fields map[string]any)
			}); ok {
				appender.AddInnerFields(targetTable, matches[0])
			}
			filtered = append(filtered, row)
		}
	}
	return filtered, nil
}

func readJSONRecord(record []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(record))
	decoder.UseNumber()
	var fields map[string]any
	if err := decoder.Decode(&fields); err != nil {
		return nil, fmt.Errorf("decode JSON record: %w", err)
	}
	return fields, nil
}

func quoteIXCInValue(value string) string {
	value = strings.ReplaceAll(value, "'", "\\'")
	return value
	//return "\\'" + value + "\\'"
}

func buildInnerSearch(
	sourceSearch *searchUtils.SearchModel,
	where interfaces.ISearchModel,
	targetContext InnerSelectContext,
	targetField string,
	values string,
) (*searchUtils.SearchModel, error) {
	targetTable := targetContext.GetTable()
	targetSearch := &searchUtils.SearchModel{
		ContextModel: targetContext,
		Table:        targetTable,
		SearchField:  qualifyField(targetTable, targetField),
		Query:        values,
		Oper:         enums.IN,
		Amount:       9999,
		Page:         1,
		SortName:     qualifyField(targetTable, "id"),
		SortOrder:    sourceSearch.SortOrder,
	}

	if where != nil {
		search, ok := where.(*searchUtils.SearchModel)
		if !ok || search == nil {
			return nil, fmt.Errorf("inner query must be a *searchUtils.SearchModel")
		}
		if len(search.Inners) > 0 {
			return nil, fmt.Errorf("nested inner queries are not supported")
		}
		targetSearch.AppendGridParams(*searchUtils.NewGridParam(
			qualifyField(targetTable, search.SearchField),
			search.Oper,
			search.Query,
			enums.AND,
			search.SecondParameter,
		))
		targetSearch.AppendGridParams(search.GridParams...)
	}

	targetSearch.ContextModel = targetContext
	targetSearch.Table = targetTable
	targetSearch.Amount = 9999
	targetSearch.Page = 1
	if targetSearch.SortName == "" {
		targetSearch.SortName = qualifyField(targetTable, "id")
	}

	return targetSearch, nil
}

func readRecordField(record any, name string) (any, bool, error) {
	name = unqualifiedField(name)
	value := reflect.ValueOf(record)
	for value.IsValid() && (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) {
		if value.IsNil() {
			return nil, false, nil
		}
		value = value.Elem()
	}
	if !value.IsValid() {
		return nil, false, nil
	}

	switch value.Kind() {
	case reflect.Struct:
		valueType := value.Type()
		for i := 0; i < value.NumField(); i++ {
			fieldInfo := valueType.Field(i)
			jsonName := strings.SplitN(fieldInfo.Tag.Get("json"), ",", 2)[0]
			if jsonName == "-" {
				continue
			}
			if jsonName == "" {
				jsonName = fieldInfo.Name
			}
			if !strings.EqualFold(name, jsonName) && !strings.EqualFold(name, fieldInfo.Name) {
				continue
			}
			fieldValue, found := indirectValue(value.Field(i))
			if !found || !fieldValue.CanInterface() {
				return nil, false, nil
			}
			return fieldValue.Interface(), true, nil
		}
	case reflect.Map:
		if value.Type().Key().Kind() != reflect.String {
			break
		}
		iter := value.MapRange()
		for iter.Next() {
			if strings.EqualFold(iter.Key().String(), name) {
				fieldValue, found := indirectValue(iter.Value())
				if !found || !fieldValue.CanInterface() {
					return nil, false, nil
				}
				return fieldValue.Interface(), true, nil
			}
		}
	default:
		return nil, false, fmt.Errorf("record type %T is not a struct or string-keyed map", record)
	}
	return nil, false, fmt.Errorf("field %q was not found on record type %T", name, record)
}

func readJSONField(record []byte, name string) (any, bool, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(record, &fields); err != nil {
		return nil, false, fmt.Errorf("decode JSON record: %w", err)
	}
	name = unqualifiedField(name)
	for fieldName, rawValue := range fields {
		if !strings.EqualFold(fieldName, name) {
			continue
		}
		if string(rawValue) == "null" {
			return nil, false, nil
		}
		decoder := json.NewDecoder(bytes.NewReader(rawValue))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, false, fmt.Errorf("decode join field %q: %w", name, err)
		}
		return value, true, nil
	}
	return nil, false, fmt.Errorf("field %q was not found in JSON record", name)
}

func indirectValue(value reflect.Value) (reflect.Value, bool) {
	for value.IsValid() && (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) {
		if value.IsNil() {
			return reflect.Value{}, false
		}
		value = value.Elem()
	}
	return value, value.IsValid()
}

func normalizeJoinValue(value any) string {
	switch typedValue := value.(type) {
	case json.Number:
		if integer, err := typedValue.Int64(); err == nil {
			return strconv.FormatInt(integer, 10)
		}
		if number, err := typedValue.Float64(); err == nil {
			return strconv.FormatFloat(number, 'g', -1, 64)
		}
	case float32:
		return strconv.FormatFloat(float64(typedValue), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(typedValue, 'g', -1, 64)
	}
	return utils.ToString(value)
}

func unqualifiedField(field string) string {
	if separator := strings.LastIndex(field, "."); separator >= 0 {
		return field[separator+1:]
	}
	return field
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
