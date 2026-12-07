package mappers

import (
	"fmt"
	"reflect"
	"strings"
)

type anyFieldInitializer interface {
	InitAny(name string, value any) error
}

// InitializeFields populates pointer fields that implement InitAny from matching model fields.
func InitializeFields(model, target any) error {
	modelValue := reflect.ValueOf(model)
	for modelValue.IsValid() && modelValue.Kind() == reflect.Pointer {
		if modelValue.IsNil() {
			return fmt.Errorf("model cannot be nil")
		}
		modelValue = modelValue.Elem()
	}
	if !modelValue.IsValid() || modelValue.Kind() != reflect.Struct {
		return fmt.Errorf("model must be a struct or pointer to struct")
	}

	targetValue := reflect.ValueOf(target)
	if !targetValue.IsValid() || targetValue.Kind() != reflect.Pointer || targetValue.IsNil() {
		return fmt.Errorf("target must be a non-nil pointer to struct")
	}
	targetValue = targetValue.Elem()
	if targetValue.Kind() != reflect.Struct {
		return fmt.Errorf("target must be a pointer to struct")
	}

	modelType := modelValue.Type()
	targetType := targetValue.Type()
	for i := 0; i < targetValue.NumField(); i++ {
		targetField := targetValue.Field(i)
		if !targetField.CanSet() || targetField.Kind() != reflect.Pointer {
			continue
		}

		instance := reflect.New(targetField.Type().Elem())
		initializer, ok := instance.Interface().(anyFieldInitializer)
		if !ok {
			continue
		}

		targetFieldInfo := targetType.Field(i)
		modelFieldIndex := -1
		for j := 0; j < modelType.NumField(); j++ {
			if strings.EqualFold(modelType.Field(j).Name, targetFieldInfo.Name) {
				modelFieldIndex = j
				break
			}
		}
		if modelFieldIndex == -1 {
			return fmt.Errorf("model field matching target field %q was not found", targetFieldInfo.Name)
		}

		modelFieldInfo := modelType.Field(modelFieldIndex)
		modelField := modelValue.Field(modelFieldIndex)
		if !modelField.CanInterface() {
			return fmt.Errorf("model field %q cannot be read", modelFieldInfo.Name)
		}

		name := strings.SplitN(modelFieldInfo.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = modelFieldInfo.Name
		}

		if err := initializer.InitAny(name, modelField.Interface()); err != nil {
			return fmt.Errorf("initialize target field %q: %w", targetFieldInfo.Name, err)
		}
		targetField.Set(instance)
	}

	return nil
}
