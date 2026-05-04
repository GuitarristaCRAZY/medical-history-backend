package utils

import (
	"reflect"

	"github.com/pjmd89/gogql/lib/resolvers"
)

// GetFieldFromParent obtiene el valor de un campo específico del parent en un resolver GraphQL
// Maneja tanto structs simples como referencias (IDs) que necesitan ser resueltas
func GetFieldFromParent(
	info resolvers.ResolverInfo,
	fieldName string,
	readFunc func(filter map[string]any) (interface{}, error),
) (result interface{}, err error) {
	parentType := reflect.TypeOf(info.Parent)
	parentValue := reflect.ValueOf(info.Parent)

	// Verificar que el parent sea un struct o un puntero a struct
	if parentType.Kind() == reflect.Ptr {
		// Si es un puntero, verificar que no sea nil y obtener el elemento subyacente
		if parentValue.IsNil() {
			return nil, nil
		}
		parentType = parentType.Elem()
		parentValue = parentValue.Elem()
	}

	if parentType.Kind() != reflect.Struct {
		return nil, nil
	}

	if parentType.Name() == fieldName {
		return info.Parent, nil
	}
	structField := parentValue.FieldByName(fieldName)

	// Si el campo no existe, retornar nil
	if !structField.IsValid() {
		return nil, nil
	}

	// Obtener el valor del campo
	fieldValue := structField.Interface()
	
	// Si el campo es nil, retornarlo directamente
	if fieldValue == nil {
		return nil, nil
	}
	
	valKind := reflect.TypeOf(fieldValue).Kind()

	if valKind == reflect.Ptr {
		valKind = reflect.TypeOf(fieldValue).Elem().Kind()
	}
	
	switch valKind {
	case reflect.Struct:
		// Si ya es un struct, retornarlo directamente
		result = fieldValue

	case reflect.Slice:
		// Si es un slice (como vacationPeriods), retornarlo directamente
		result = fieldValue

	case reflect.Array:
		// Si es un array (probablemente un ID), hacer la lectura
		if readFunc != nil {
			data, readErr := readFunc(map[string]any{"_id": fieldValue})
			if readErr != nil {
				return nil, readErr
			}

			// El resultado del Read siempre es un slice, obtener el primer elemento
			dataValue := reflect.ValueOf(data)
			if dataValue.Kind() == reflect.Slice {
				if dataValue.Len() == 0 {
					return nil, nil
				}
				result = dataValue.Index(0).Interface()
			} else {
				result = data
			}
		}
	default:
		// Para otros tipos (string, int, bool, etc.), retornar directamente
		result = fieldValue
	}

	return result, nil
}
