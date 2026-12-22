package basetable

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/caioramos42/ORM_IXC_GOLang/decorators"
	"github.com/caioramos42/ORM_IXC_GOLang/interfaces"
	"github.com/caioramos42/ORM_IXC_GOLang/model/searchUtils"
)

type FieldMetadata struct {
	Name string
	Type reflect.Type
}

type Context[T any] struct {
	table   string
	model   *T
	fields  []FieldMetadata
	manager interfaces.ISelectManager
}

func NewContext[T any](table string, model *T, manager interfaces.ISelectManager) *Context[T] {
	return &Context[T]{
		table:   table,
		model:   model,
		manager: manager,
	}
}

func (c *Context[T]) Get() *T {
	return c.model
}

func (c *Context[T]) SelectByFilter(search *searchUtils.SearchModel) ([]T, error) {
	if c == nil {
		return nil, fmt.Errorf("select context cannot be nil")
	}
	if c.manager == nil {
		return nil, fmt.Errorf("select manager is not configured")
	}
	if search == nil {
		return nil, fmt.Errorf("search model cannot be nil")
	}

	records, err := c.manager.Select(search)
	if err != nil {
		return nil, err
	}
	results := make([]T, 0, len(records))
	for i, record := range records {
		var model T
		if err := unmarshalIXCRecord(record, &model); err != nil {
			return nil, fmt.Errorf("decode select result %d for table %q: %w", i, c.table, err)
		}
		results = append(results, model)
	}
	return results, nil
}

func (c *Context[T]) SelectRawByFilter(search *searchUtils.SearchModel) ([]json.RawMessage, error) {
	if c == nil {
		return nil, fmt.Errorf("select context cannot be nil")
	}
	if c.manager == nil {
		return nil, fmt.Errorf("select manager is not configured")
	}
	if search == nil {
		return nil, fmt.Errorf("search model cannot be nil")
	}
	return c.manager.Select(search)
}

func unmarshalIXCRecord(data []byte, target any) error {
	if err := json.Unmarshal(data, target); err == nil {
		return nil
	}

	targetValue := reflect.ValueOf(target)
	if !targetValue.IsValid() || targetValue.Kind() != reflect.Pointer || targetValue.IsNil() {
		return fmt.Errorf("target must be a non-nil pointer")
	}
	targetValue = targetValue.Elem()
	if targetValue.Kind() != reflect.Struct {
		return unmarshalIXCValue(data, targetValue)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for i := 0; i < targetValue.NumField(); i++ {
		fieldInfo := targetValue.Type().Field(i)
		fieldValue := targetValue.Field(i)
		if !fieldInfo.IsExported() || !fieldValue.CanSet() {
			continue
		}

		name := strings.SplitN(fieldInfo.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = fieldInfo.Name
		}
		rawValue, exists := fields[name]
		if !exists {
			continue
		}
		if err := unmarshalIXCValue(rawValue, fieldValue); err != nil {
			return fmt.Errorf("decode field %q: %w", name, err)
		}
	}
	return nil
}

func unmarshalIXCValue(data []byte, target reflect.Value) error {
	if !target.CanSet() {
		return fmt.Errorf("target value cannot be set")
	}
	if target.Kind() == reflect.Pointer && isNumericKind(target.Type().Elem().Kind()) {
		var value string
		if err := json.Unmarshal(data, &value); err == nil && strings.TrimSpace(value) == "" {
			target.SetZero()
			return nil
		}
	}
	if err := json.Unmarshal(data, target.Addr().Interface()); err == nil {
		return nil
	}

	if string(data) == "null" {
		return json.Unmarshal(data, target.Addr().Interface())
	}

	for target.Kind() == reflect.Pointer {
		if target.IsNil() {
			target.Set(reflect.New(target.Type().Elem()))
		}
		target = target.Elem()
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch target.Kind() {
	case reflect.String:
		target.SetString(value)
	case reflect.Bool:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "s", "sim", "yes", "y", "1", "true":
			target.SetBool(true)
		case "n", "não", "nao", "no", "0", "false":
			target.SetBool(false)
		default:
			return fmt.Errorf("invalid boolean value %q", value)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		parsed, err := strconv.ParseInt(value, 10, target.Type().Bits())
		if err != nil {
			return err
		}
		target.SetInt(parsed)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		parsed, err := strconv.ParseUint(value, 10, target.Type().Bits())
		if err != nil {
			return err
		}
		target.SetUint(parsed)
	case reflect.Float32, reflect.Float64:
		parsed, err := strconv.ParseFloat(value, target.Type().Bits())
		if err != nil {
			return err
		}
		target.SetFloat(parsed)
	default:
		return fmt.Errorf("cannot convert a JSON string to %s", target.Type())
	}
	return nil
}

func isNumericKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func (c *Context[T]) AppendFields() error {
	if c == nil || c.model == nil {
		return fmt.Errorf("cannot read fields from a nil model")
	}

	modelType := reflect.TypeOf(c.model)
	for modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}
	if modelType.Kind() != reflect.Struct {
		return fmt.Errorf("model type %s is not a struct", modelType)
	}

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		if !field.IsExported() {
			continue
		}

		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}

		c.fields = append(c.fields, FieldMetadata{
			Name: name,
			Type: field.Type,
		})
	}

	return nil
}

func (c *Context[T]) GetFields() []FieldMetadata {
	return append([]FieldMetadata(nil), c.fields...)
}

func (c *Context[T]) GetTable() string {
	return c.table
}

func (c *Context[T]) GetSelectManager() interfaces.ISelectManager {
	if c == nil {
		return nil
	}
	return c.manager
}

func (c *Context[T]) ToJson() ([]byte, error) {
	return json.Marshal(c.model)
}

func (c *Context[T]) Printable(value any) (string, error) {
	if c == nil {
		return "", fmt.Errorf("cannot print with a nil context")
	}
	return decorators.Printable(value)
}

func (c *Context[T]) ToClass() (interface{}, error) {
	return c.model, nil
}
