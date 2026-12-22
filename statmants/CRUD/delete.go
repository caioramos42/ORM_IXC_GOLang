package crud

import (
	"fmt"
	"reflect"
	"strconv"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type DeleteModel[T any] struct {
	Context MutationContext[T]
	search  *searchUtils.SearchModel
	err     error
}

func Delete[T any](context MutationContext[T]) *DeleteModel[T] {
	return &DeleteModel[T]{Context: context}
}

func (d *DeleteModel[T]) Where(conditions ...*searchUtils.SearchModel) *DeleteModel[T] {
	if d.err != nil {
		return d
	}
	selectModel := Select(d.Context).Where(conditions...)
	d.search, d.err = selectModel.Search()
	return d
}

func (d *DeleteModel[T]) Execute() (int, error) {
	if d.err != nil {
		return 0, d.err
	}
	if isNil(d.Context) {
		return 0, fmt.Errorf("delete context cannot be nil")
	}
	if d.search == nil {
		return 0, fmt.Errorf("delete requires Where")
	}
	manager, err := recordManager(d.Context)
	if err != nil {
		return 0, err
	}
	rows, err := d.Context.SelectByFilter(d.search)
	if err != nil {
		return 0, fmt.Errorf("select records for delete: %w", err)
	}
	count := 0
	for _, row := range rows {
		id, err := recordID(row)
		if err != nil {
			return count, err
		}
		if err := manager.DeleteRecord(d.Context.GetTable(), id); err != nil {
			return count, fmt.Errorf("delete record %s: %w", id, err)
		}
		count++
	}
	return count, nil
}

func recordID(record any) (string, error) {
	value := reflect.ValueOf(record)
	for value.IsValid() && (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) {
		if value.IsNil() {
			return "", fmt.Errorf("selected record has nil value")
		}
		value = value.Elem()
	}
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return "", fmt.Errorf("selected record %T is not a struct", record)
	}
	typ := value.Type()
	for i := 0; i < value.NumField(); i++ {
		field := typ.Field(i)
		name := field.Tag.Get("json")
		if comma := len(name); comma > 0 {
			if index := indexByte(name, ','); index >= 0 {
				name = name[:index]
			}
		}
		if name != "id" && field.Name != "ID" {
			continue
		}
		id := value.Field(i)
		for id.Kind() == reflect.Pointer || id.Kind() == reflect.Interface {
			if id.IsNil() {
				return "", fmt.Errorf("selected record has empty id")
			}
			id = id.Elem()
		}
		switch id.Kind() {
		case reflect.String:
			if id.String() != "" {
				return id.String(), nil
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return strconv.FormatInt(id.Int(), 10), nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return strconv.FormatUint(id.Uint(), 10), nil
		}
		return "", fmt.Errorf("selected record has empty or unsupported id")
	}
	return "", fmt.Errorf("selected record %T has no id field", record)
}

func indexByte(value string, target byte) int {
	for i := range value {
		if value[i] == target {
			return i
		}
	}
	return -1
}
