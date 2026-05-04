package reportgenerator

import (
	"encoding/base64"
	"fmt"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

// generateReportQuery genera un reporte CSV y lo retorna como base64
func (o *generateDoc) generateReportQuery(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Extraer y validar argumentos
	modelName, pageSize, startPage, endPage, valErr := o.validateReportArgs(info.Args)
	if valErr != nil {
		return nil, definitionError.NewFatal(valErr.Error(), nil)
	}

	// Crear SpillWriter
	sw, swErr := NewSpillWriter()
	if swErr != nil {
		return nil, definitionError.NewFatal(swErr.Error(), nil)
	}
	defer sw.Cleanup() // Siempre limpiar archivo temporal

	// Generar CSV
	recordCount, genErr := o.GenerateCSVToWriterWithCount(sw, modelName, pageSize, startPage, endPage, info)
	if genErr != nil {
		return nil, definitionError.NewFatal(genErr.Error(), nil)
	}

	// Obtener bytes (desde buffer o archivo temporal)
	csvBytes, bytesErr := sw.Bytes()
	if bytesErr != nil {
		return nil, definitionError.NewFatal(bytesErr.Error(), nil)
	}

	// Convertir a base64
	base64Content := base64.StdEncoding.EncodeToString(csvBytes)

	canonical := normalizeModelName(modelName)
	filename := canonical + ".csv"

	// Retornar struct ReportData
	r = models.ReportData{
		Content:     base64Content,
		Filename:    filename,
		MimeType:    "text/csv",
		Size:        int(sw.Size()),
		RecordCount: recordCount,
		Spilled:     sw.IsSpilled(),
	}

	return
}

// validateReportArgs valida y extrae los argumentos de la query
func (o *generateDoc) validateReportArgs(args map[string]interface{}) (modelName string, pageSize, startPage, endPage *int64, err error) {
	// Validar model (requerido)
	if modelArg, ok := args["model"].(string); ok && modelArg != "" {
		modelName = modelArg
	} else {
		err = fmt.Errorf("model is required")
		return
	}

	// pageSize (opcional)
	if ps, ok := args["pageSize"].(int64); ok && ps > 0 {
		pageSize = &ps
	}

	// pagesRange (opcional)
	if pagesRange, ok := args["pagesRange"].(map[string]interface{}); ok {
		if sp, ok := pagesRange["startPage"].(int64); ok && sp > 0 {
			startPage = &sp
		}
		if ep, ok := pagesRange["endPage"].(int64); ok {
			if startPage != nil && ep >= *startPage {
				endPage = &ep
			} else if startPage == nil {
				err = fmt.Errorf("pagesRange.endPage requires pagesRange.startPage")
				return
			} else {
				err = fmt.Errorf("pagesRange.endPage must be >= startPage")
				return
			}
		}
	}

	// Validar consistencia de paginación
	if (pageSize != nil && (startPage == nil || endPage == nil)) ||
		(pageSize == nil && (startPage != nil || endPage != nil)) {
		err = fmt.Errorf("pageSize and pagesRange must be provided together or not at all")
		return
	}

	return
}
