package crud

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type UpdateModel[T any] struct {
	Context MutationContext[T]
	search  *searchUtils.SearchModel
	values  any
	err     error
}

func Update[T any](context MutationContext[T]) *UpdateModel[T] {
	return &UpdateModel[T]{Context: context}
}

func (u *UpdateModel[T]) Where(conditions ...*searchUtils.SearchModel) *UpdateModel[T] {
	if u.err != nil {
		return u
	}
	selectModel := Select(u.Context).Where(conditions...)
	u.search, u.err = selectModel.Search()
	return u
}

func (u *UpdateModel[T]) Values(values any) *UpdateModel[T] {
	if u.err != nil {
		return u
	}
	if values == nil {
		u.err = fmt.Errorf("update values cannot be nil")
		return u
	}
	value := reflect.ValueOf(values)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			u.err = fmt.Errorf("update values cannot be nil")
			return u
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct && !(value.Kind() == reflect.Map && value.Type().Key().Kind() == reflect.String) {
		u.err = fmt.Errorf("update values must be a struct, pointer to struct, or string-keyed map")
		return u
	}
	u.values = values
	return u
}

func (u *UpdateModel[T]) Execute() (int, error) {
	if u.err != nil {
		return 0, u.err
	}
	if isNil(u.Context) {
		return 0, fmt.Errorf("update context cannot be nil")
	}
	if u.search == nil {
		return 0, fmt.Errorf("update requires Where")
	}
	if u.values == nil {
		return 0, fmt.Errorf("update requires Values")
	}
	manager, err := recordManager(u.Context)
	if err != nil {
		return 0, err
	}
	rows, err := u.Context.SelectByFilter(u.search)
	if err != nil {
		return 0, fmt.Errorf("select records for update: %w", err)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	count := 0
	for _, row := range rows {
		id, err := recordID(row)
		if err != nil {
			return count, err
		}
		body, err := updatePayload(u.values, id)
		if err != nil {
			return count, err
		}
		if err := manager.UpdateRecord(u.Context.GetTable(), id, body); err != nil {
			return count, fmt.Errorf("update record %s: %w", id, err)
		}
		count++
	}
	return count, nil
}

func updatePayload(values any, id string) ([]byte, error) {
	data, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode update values: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return nil, fmt.Errorf("update values must encode as a JSON object")
	}
	for key, raw := range fields {
		if strings.EqualFold(key, "id") {
			delete(fields, key)
			break
		}
		if string(raw) == "null" {
			delete(fields, key)
		}
	}
	encodedID, _ := json.Marshal(id)
	fields["id"] = encodedID
	body, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("encode update payload: %w", err)
	}
	return body, nil
}

var _ interfaces.IRecordManager
