package reportgenerator

import (
	"encoding/csv"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GenerateCSVToWriterWithCount genera un CSV directamente en el writer y retorna el número de registros
func (o *generateDoc) GenerateCSVToWriterWithCount(w io.Writer, modelName string, pageSize, startPage, endPage *int64, info resolvers.ResolverInfo) (recordCount int, err error) {
	norm := normalizeModelName(modelName)
	var raw interface{}
	var readErr error

	// Construir opciones de paginación para MongoDB si se especifica
	var opts []*options.FindOptions
	if pageSize != nil && startPage != nil && endPage != nil {
		skip := int64((*startPage - 1) * *pageSize)
		limit := int64((*endPage - *startPage + 1) * *pageSize)

		paginationOptions := options.FindOptions{
			Skip:  &skip,
			Limit: &limit,
		}
		opts = append(opts, &paginationOptions)
	}

	where := info.Directives["search"]

	// Leer datos del modelo con opciones de paginación
	switch norm {
	case "user":
		raw, readErr = o.userModel.Read(where, opts)
	case "stockmovement":
		raw, readErr = o.stockMovModel.Read(where, opts)
	case "restperiod":
		raw, readErr = o.restPModel.Read(where, opts)
	case "medicalevaluation":
		raw, readErr = o.medicalEvModel.Read(where, opts)
	case "item":
		raw, readErr = o.itemModel.Read(where, opts)
	case "itemcategory":
		raw, readErr = o.itemCatModel.Read(where, opts)
	case "jobtitle":
		raw, readErr = o.jobTitleModel.Read(where, opts)
	case "movementconcept":
		raw, readErr = o.movConceptModel.Read(where, opts)
	case "movementdetail":
		raw, readErr = o.movDetailModel.Read(where, opts)
	case "workcenter":
		raw, readErr = o.workCenterModel.Read(where, opts)
	default:
		err = fmt.Errorf("unknown model: %s (supported: user, stockmovement, restperiod, medicalevaluation, item, itemcategory, jobtitle, movementconcept, movementdetail, workcenter)", modelName)
		return
	}

	if readErr != nil {
		err = fmt.Errorf("error reading model %s: %w", modelName, readErr)
		return
	}

	// Escribir CSV directamente al writer
	recordCount, err = WriteCSVFromSliceWithCount(w, raw, modelName)
	if err != nil {
		err = fmt.Errorf("error writing csv: %w", err)
		return
	}

	return
}

// WriteCSVFromSliceWithCount escribe un slice de structs al writer y retorna el número de registros
func WriteCSVFromSliceWithCount(w io.Writer, slice interface{}, modelName string) (recordCount int, err error) {
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Slice {
		err = fmt.Errorf("WriteCSVFromSliceWithCount expects a slice, got %T", slice)
		return
	}

	recordCount = v.Len()

	// Determinar tipo de elemento (manejar slice de punteros)
	elemType := v.Type().Elem()
	isPtrElem := false
	if elemType.Kind() == reflect.Ptr {
		isPtrElem = true
		elemType = elemType.Elem()
	}

	// Construir headers aplanando structs anidados
	var headers []string
	var fieldIndices [][]int // Para rastrear la ruta a cada campo (incluyendo anidados)

	for i := 0; i < elemType.NumField(); i++ {
		f := elemType.Field(i)
		if f.PkgPath != "" { // campo no exportado
			continue
		}

		// Verificar si el campo es un struct anidado que debemos aplanar
		fieldType := f.Type
		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}

		if shouldFlattenStruct(fieldType) {
			// Aplanar struct anidado
			parentHeader, parentExists := getFieldTranslation(modelName, f.Name)
			if !parentExists {
				// Si el campo padre no tiene traducción, omitir todo el struct anidado
				continue
			}
			nestedModelName := normalizeModelName(fieldType.Name())
			for j := 0; j < fieldType.NumField(); j++ {
				nestedField := fieldType.Field(j)
				if nestedField.PkgPath != "" {
					continue
				}
				// Crear header con prefijo: "Examen Físico - General"
				nestedHeader, nestedExists := getFieldTranslation(nestedModelName, nestedField.Name)
				if !nestedExists {
					// Omitir campo anidado sin traducción
					continue
				}
				headers = append(headers, parentHeader+" - "+nestedHeader)
				fieldIndices = append(fieldIndices, []int{i, j})
			}
		} else {
			// Campo simple
			headerName, exists := getFieldTranslation(modelName, f.Name)
			if !exists {
				// Omitir campo sin traducción
				continue
			}
			headers = append(headers, headerName)
			fieldIndices = append(fieldIndices, []int{i})
		}
	}

	if recordCount == 0 {
		// Escribir solo headers aunque no haya datos
		csvw := csv.NewWriter(w)
		if len(headers) > 0 {
			if err = csvw.Write(headers); err != nil {
				return
			}
		}
		csvw.Flush()
		return
	}

	csvw := csv.NewWriter(w)

	// Escribir headers
	if err = csvw.Write(headers); err != nil {
		return
	}

	// Escribir filas
	for i := 0; i < recordCount; i++ {
		rowVal := v.Index(i)
		if isPtrElem && rowVal.Kind() == reflect.Ptr {
			if rowVal.IsNil() {
				// Fila vacía
				empty := make([]string, len(headers))
				if err = csvw.Write(empty); err != nil {
					return
				}
				continue
			}
			rowVal = rowVal.Elem()
		}

		row := []string{}
		for _, indices := range fieldIndices {
			if len(indices) == 1 {
				// Campo simple
				fv := rowVal.Field(indices[0])
				row = append(row, fieldToString(fv))
			} else if len(indices) == 2 {
				// Campo anidado
				parentField := rowVal.Field(indices[0])
				// Manejar punteros a structs
				if parentField.Kind() == reflect.Ptr {
					if parentField.IsNil() {
						row = append(row, "")
						continue
					}
					parentField = parentField.Elem()
				}
				if parentField.Kind() == reflect.Struct {
					nestedField := parentField.Field(indices[1])
					row = append(row, fieldToString(nestedField))
				} else {
					row = append(row, "")
				}
			}
		}

		if err = csvw.Write(row); err != nil {
			return
		}
	}

	csvw.Flush()
	err = csvw.Error()
	return
}

// shouldFlattenStruct determina si un tipo de struct debe ser aplanado en columnas separadas
func shouldFlattenStruct(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}

	// No aplanar tipos especiales de MongoDB y scalars
	pkgPath := t.PkgPath()
	typeName := t.Name()

	// Excluir tipos de MongoDB
	if pkgPath == "go.mongodb.org/mongo-driver/bson/primitive" {
		return false
	}

	// Excluir mongomodel.Model
	if pkgPath == "github.com/pjmd89/mongomodel/mongomodel" && typeName == "Model" {
		return false
	}

	// Excluir scalars personalizados
	if pkgPath == "medical_history_go_backend/resolvers/scalars" {
		return false
	}

	// Excluir enums
	if strings.Contains(pkgPath, "/enums") {
		return false
	}

	// Aplanar structs de modelos (PhysicalExamination, MedicalRecord, etc.)
	if pkgPath == "medical_history_go_backend/models" {
		return true
	}

	return false
}

// fieldToString convierte un campo reflect.Value a string
func fieldToString(fv reflect.Value) string {
	// Primero verificar si es un ObjectID (antes del switch)
	if fv.IsValid() && fv.Type().PkgPath() == "go.mongodb.org/mongo-driver/bson/primitive" && fv.Type().Name() == "ObjectID" {
		oid := fv.Interface().(primitive.ObjectID)
		return oid.Hex()
	}

	// Verificar si es un DateTime (scalars.DateTime)
	if fv.IsValid() && fv.Type().PkgPath() == "medical_history_go_backend/resolvers/scalars" && fv.Type().Name() == "DateTime" {
		unixSeconds := fv.Int()
		if unixSeconds == 0 {
			return ""
		}
		// Cargar zona horaria de Caracas, Venezuela (UTC-4)
		caracasLoc, err := time.LoadLocation("America/Caracas")
		if err != nil {
			// Fallback a UTC-4 manual si no se puede cargar la zona horaria
			caracasLoc = time.FixedZone("VET", -4*60*60)
		}
		t := time.Unix(unixSeconds, 0).In(caracasLoc)
		return t.Format("02/01/2006") // dd/mm/yyyy
	}

	// Verificar si es un Enum (tipos del paquete enums)
	if fv.IsValid() && strings.Contains(fv.Type().PkgPath(), "/enums") {
		enumValue := fv.String()
		return getEnumTranslation(enumValue)
	}

	switch fv.Kind() {
	case reflect.String:
		return fv.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(fv.Uint(), 10)
	case reflect.Bool:
		if fv.Bool() {
			return "SI"
		}
		return "NO"
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(fv.Float(), 'f', -1, 64)
	case reflect.Struct:
		// Otros structs
		return fmt.Sprint(fv.Interface())
	default:
		return fmt.Sprint(fv.Interface())
	}
}

// normalizeModelName genera una clave canónica del nombre del modelo
func normalizeModelName(s string) string {
	x := strings.TrimSpace(strings.ToLower(s))

	// Quitar separadores comunes
	replacer := strings.NewReplacer(" ", "", "_", "", "-", "")
	x = replacer.Replace(x)

	// Alias conocidos
	aliases := map[string]string{
		"user":               "user",
		"users":              "user",
		"stockmovement":      "stockmovement",
		"stockmovements":     "stockmovement",
		"stockmove":          "stockmovement",
		"restperiod":         "restperiod",
		"restperiods":        "restperiod",
		"medicalevaluation":  "medicalevaluation",
		"medicalevaluations": "medicalevaluation",
		"item":               "item",
		"items":              "item",
		"itemcategory":       "itemcategory",
		"itemcategories":     "itemcategory",
		"jobtitle":           "jobtitle",
		"jobtitles":          "jobtitle",
		"movementconcept":    "movementconcept",
		"movementconcepts":   "movementconcept",
		"movementdetail":     "movementdetail",
		"movementdetails":    "movementdetail",
		"workcenter":         "workcenter",
		"workcenters":        "workcenter",
	}

	if v, ok := aliases[x]; ok {
		return v
	}

	// Fallback: quitar plural simple
	if strings.HasSuffix(x, "s") {
		base := strings.TrimSuffix(x, "s")
		if v, ok := aliases[base]; ok {
			return v
		}
	}

	return x
}
