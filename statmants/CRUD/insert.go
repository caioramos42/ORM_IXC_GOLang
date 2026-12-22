package crud

import (
	"encoding/json"
	"fmt"
	"reflect"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
)

type MutationContext[T any] interface {
	SelectContext[T]
	GetSelectManager() interfaces.ISelectManager
}

type InsertModel[T any] struct {
	Context MutationContext[T]
	values  any
	err     error
}

func Insert[T any](context MutationContext[T]) *InsertModel[T] {
	return &InsertModel[T]{Context: context}
}

func (i *InsertModel[T]) Values(values any) *InsertModel[T] {
	if i.err != nil {
		return i
	}
	if values == nil {
		i.err = fmt.Errorf("insert values cannot be nil")
		return i
	}
	value := reflect.ValueOf(values)
	if value.Kind() == reflect.Pointer && value.IsNil() {
		i.err = fmt.Errorf("insert values cannot be nil")
		return i
	}
	if value.Kind() != reflect.Struct && !(value.Kind() == reflect.Pointer && value.Elem().Kind() == reflect.Struct) {
		i.err = fmt.Errorf("insert values must be a struct or pointer to struct")
		return i
	}
	i.values = values
	return i
}

func (i *InsertModel[T]) Execute() error {
	if i.err != nil {
		return i.err
	}
	if isNil(i.Context) {
		return fmt.Errorf("insert context cannot be nil")
	}
	if i.values == nil {
		return fmt.Errorf("insert requires Values")
	}
	manager, err := recordManager(i.Context)
	if err != nil {
		return err
	}
	body, err := json.Marshal(i.values)
	if err != nil {
		return fmt.Errorf("encode insert values: %w", err)
	}
	return manager.InsertRecord(i.Context.GetTable(), body)
}

func recordManager[T any](context MutationContext[T]) (interfaces.IRecordManager, error) {
	selectManager := context.GetSelectManager()
	manager, ok := selectManager.(interfaces.IRecordManager)
	if !ok || isNil(manager) {
		return nil, fmt.Errorf("configured manager does not support record mutations")
	}
	return manager, nil
}
